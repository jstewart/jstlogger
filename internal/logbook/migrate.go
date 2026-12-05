package logbook

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strconv"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// ErrSchemaTooNew is returned (wrapped) when the database was migrated by a
// newer version of the program than this one.
var ErrSchemaTooNew = errors.New("logbook: database schema is newer than this program")

// migrationName matches NNNN_description.sql.
var migrationName = regexp.MustCompile(`^([0-9]+)_[^/]+\.sql$`)

// migration is one schema migration file.
type migration struct {
	version int
	name    string
}

// migrate applies every migration in fsys newer than the database's
// user_version, each in its own transaction, and records its number in
// user_version.
//
// If backup is not nil and there are migrations to apply to a database that
// is not new and empty, migrate first calls backup with the database's
// current version, outside any transaction. If backup fails, nothing is
// applied.
func migrate(ctx context.Context, db *sql.DB, fsys fs.FS, backup func(ctx context.Context, from int) error) error {
	ms, err := loadMigrations(fsys)
	if err != nil {
		return fmt.Errorf("logbook: migrate: %w", err)
	}

	var current int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return fmt.Errorf("logbook: migrate: read user_version: %w", err)
	}
	if current < 0 {
		return fmt.Errorf("logbook: migrate: invalid database version %d", current)
	}
	if current > len(ms) {
		return fmt.Errorf("logbook: migrate: database at version %d, latest known is %d: %w",
			current, len(ms), ErrSchemaTooNew)
	}

	if backup != nil && current < len(ms) {
		fresh, err := isFreshDB(ctx, db)
		if err != nil {
			return fmt.Errorf("logbook: migrate: %w", err)
		}
		if !fresh {
			if err := backup(ctx, current); err != nil {
				return fmt.Errorf("logbook: migrate: back up before migrating from version %d: %w", current, err)
			}
		}
	}

	for _, m := range ms[current:] {
		if err := applyMigration(ctx, db, fsys, m); err != nil {
			return fmt.Errorf("logbook: migrate: %s: %w", m.name, err)
		}
	}
	return nil
}

// loadMigrations lists the *.sql files in fsys sorted by number. It rejects
// malformed names, duplicate numbers and gaps, so the result's element i is
// migration i+1.
func loadMigrations(fsys fs.FS) ([]migration, error) {
	names, err := fs.Glob(fsys, "*.sql")
	if err != nil {
		return nil, fmt.Errorf("list migrations: %w", err)
	}

	ms := make([]migration, 0, len(names))
	for _, name := range names {
		m := migrationName.FindStringSubmatch(name)
		if m == nil {
			return nil, fmt.Errorf("migration %q: name must be NNNN_description.sql", name)
		}
		v, err := strconv.Atoi(m[1])
		if err != nil || v < 1 {
			return nil, fmt.Errorf("migration %q: number must be a positive integer", name)
		}
		ms = append(ms, migration{version: v, name: name})
	}
	slices.SortFunc(ms, func(a, b migration) int { return cmp.Compare(a.version, b.version) })

	for i, m := range ms {
		want := i + 1
		switch {
		case m.version < want:
			return nil, fmt.Errorf("duplicate migration number %d: %q and %q", m.version, ms[i-1].name, m.name)
		case m.version > want:
			return nil, fmt.Errorf("missing migration %d before %q", want, m.name)
		}
	}
	return ms, nil
}

// applyMigration runs m and sets user_version to its number in one
// transaction.
func applyMigration(ctx context.Context, db *sql.DB, fsys fs.FS, m migration) (err error) {
	body, err := fs.ReadFile(fsys, m.name)
	if err != nil {
		return fmt.Errorf("read: %w", err)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() {
		if err != nil {
			err = errors.Join(err, rollback(tx, err))
		}
	}()

	if _, err := tx.ExecContext(ctx, string(body)); err != nil {
		return fmt.Errorf("exec: %w", err)
	}
	// PRAGMA takes no placeholders; m.version is an integer parsed from the
	// file name, never user input.
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", m.version)); err != nil {
		return fmt.Errorf("set user_version: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// rollback rolls tx back after cause made it fail. It ignores the error
// from a transaction that has already been committed or rolled back, and
// the "no transaction is active" error when cause is one after which SQLite
// may roll the transaction back by itself (see autoRollbackCodes), so that
// it does not hide cause behind a confusing rollback failure.
func rollback(tx *sql.Tx, cause error) error {
	err := tx.Rollback()
	if err == nil || errors.Is(err, sql.ErrTxDone) {
		return nil
	}
	if sqliteCode(err) == sqlite3.SQLITE_ERROR && slices.Contains(autoRollbackCodes, sqliteCode(cause)) {
		return nil
	}
	return fmt.Errorf("rollback: %w", err)
}

// autoRollbackCodes are the primary SQLite result codes after which SQLite
// may have rolled back the transaction by itself. See
// https://www.sqlite.org/lang_transaction.html.
var autoRollbackCodes = []int{
	sqlite3.SQLITE_FULL,
	sqlite3.SQLITE_IOERR,
	sqlite3.SQLITE_BUSY,
	sqlite3.SQLITE_NOMEM,
	sqlite3.SQLITE_INTERRUPT,
}

// sqliteCode returns the primary SQLite result code of the *sqlite.Error
// that err wraps, or -1 if it wraps none. Extended result codes keep the
// primary code in their low byte.
func sqliteCode(err error) int {
	sqliteErr, ok := errors.AsType[*sqlite.Error](err)
	if !ok {
		return -1
	}
	return sqliteErr.Code() & 0xff
}
