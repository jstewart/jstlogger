package logbook

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jstewart/jstlogger/migrations"
)

// ErrSchemaTooOld is returned (wrapped) by OpenReadOnly when the logbook
// needs migrations, which only Open applies.
var ErrSchemaTooOld = errors.New("logbook: database schema is older than this program")

// readOnlyPragmas are the DSN parameters OpenReadOnly opens the logbook with.
// query_only makes SQLite itself refuse every write, on each connection.
// mode=rw never creates the logbook, but lets SQLite create the -wal and -shm
// files a WAL logbook is read through; with mode=ro, opening it fails when no
// other program has it open.
const readOnlyPragmas = "mode=rw&_pragma=busy_timeout(5000)&_pragma=query_only(1)"

// OpenReadOnly opens the existing SQLite logbook at path for reading: every
// method that writes fails, as the database refuses it. The logbook is never
// created, backed up or migrated, so one with an older schema is an error
// wrapping ErrSchemaTooOld. It can be used while jstlogger has the logbook
// open.
func OpenReadOnly(ctx context.Context, path string) (*SQLiteStore, error) {
	// Opening a missing file with mode=rw fails with a vaguer error; check
	// first so the user is told the logbook is not there.
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("logbook: open read-only: %w", err)
	}
	dsn, err := sqliteDSN(path, readOnlyPragmas)
	if err != nil {
		return nil, fmt.Errorf("logbook: open %s read-only: %w", path, err)
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("logbook: open %s read-only: %w", path, err)
	}
	if err := checkSchema(ctx, db); err != nil {
		return nil, errors.Join(fmt.Errorf("logbook: open %s read-only: %w", path, err), db.Close())
	}
	return &SQLiteStore{db: db, now: time.Now}, nil
}

// checkSchema returns an error unless db is at the latest schema version.
func checkSchema(ctx context.Context, db *sql.DB) error {
	ms, err := loadMigrations(migrations.FS)
	if err != nil {
		return err
	}
	var current int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return fmt.Errorf("read user_version: %w", err)
	}
	switch {
	case current < len(ms):
		return fmt.Errorf("database at version %d, latest is %d: %w", current, len(ms), ErrSchemaTooOld)
	case current > len(ms):
		return fmt.Errorf("database at version %d, latest known is %d: %w", current, len(ms), ErrSchemaTooNew)
	}
	return nil
}
