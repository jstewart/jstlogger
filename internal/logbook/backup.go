package logbook

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

// keepBackups is how many pre-migration backups of a logbook are kept;
// older ones are deleted after each new backup.
const keepBackups = 5

// backupTimeLayout formats a backup's UTC creation time in its file name.
const backupTimeLayout = "20060102T150405Z"

// Backup describes a copy of the logbook made before migrating it.
type Backup struct {
	// Path is the backup file, named <logbook>.bak-v<version>-<UTC time>,
	// where version is the schema version the logbook had before migrating.
	Path string
	// PruneErr is any error deleting older backups beyond the newest few
	// kept. The backup itself succeeded; callers should warn about it.
	PruneErr error
}

// backupPath returns the name of the backup of the logbook at dbPath, taken
// at schema version from at time at.
func backupPath(dbPath string, from int, at time.Time) string {
	return fmt.Sprintf("%s.bak-v%d-%s", dbPath, from, at.UTC().Format(backupTimeLayout))
}

// isFreshDB reports whether db is a new, empty database: user_version 0
// and no schema objects.
func isFreshDB(ctx context.Context, db *sql.DB) (bool, error) {
	var version int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&version); err != nil {
		return false, fmt.Errorf("read user_version: %w", err)
	}
	if version != 0 {
		return false, nil
	}
	var objects int
	if err := db.QueryRowContext(ctx, "SELECT count(*) FROM sqlite_master").Scan(&objects); err != nil {
		return false, fmt.Errorf("read schema: %w", err)
	}
	return objects == 0, nil
}

// backupDB copies the logbook db, stored at dbPath and at schema version
// from, to backupPath(dbPath, from, at) with VACUUM INTO, readable only by
// its owner, then deletes all but the newest keepBackups backups. It fails
// if the backup file already exists. A failure to delete old backups does
// not fail the backup; it is returned in Backup.PruneErr. It must not be
// called inside a transaction.
func backupDB(ctx context.Context, db *sql.DB, dbPath string, from int, at time.Time) (Backup, error) {
	path := backupPath(dbPath, from, at)
	if err := vacuumInto(ctx, db, path); err != nil {
		return Backup{}, fmt.Errorf("logbook: back up %s to %s: %w", dbPath, path, err)
	}
	return Backup{Path: path, PruneErr: pruneBackups(dbPath, path, keepBackups)}, nil
}

// vacuumInto writes a copy of db to a new file at path, readable only by
// its owner. The file is created empty with owner-only permissions first,
// so the copy is never readable by others, and so an existing file is
// never overwritten.
func vacuumInto(ctx context.Context, db *sql.DB, path string) (err error) {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return fmt.Errorf("create: %w", err)
	}
	defer func() {
		if err != nil {
			if rmErr := os.Remove(path); rmErr != nil {
				err = errors.Join(err, fmt.Errorf("remove incomplete backup: %w", rmErr))
			}
		}
	}()
	if closeErr := f.Close(); closeErr != nil {
		return fmt.Errorf("close: %w", closeErr)
	}
	// VACUUM INTO accepts an empty target file.
	if _, execErr := db.ExecContext(ctx, "VACUUM INTO ?", path); execErr != nil {
		return fmt.Errorf("vacuum into: %w", execErr)
	}
	// Set the mode explicitly in case the umask or SQLite changed it.
	if chmodErr := os.Chmod(path, 0o600); chmodErr != nil {
		return fmt.Errorf("chmod: %w", chmodErr)
	}
	return nil
}

// backupFile is a backup found next to a logbook.
type backupFile struct {
	name string
	at   time.Time
}

// pruneBackups deletes all but the newest keep backups of the logbook at
// dbPath, ordered by the time in their names. The backup at current is
// always kept and counts toward keep, even if a clock set backwards makes
// older backups look newer. Files whose names do not match the backup
// pattern are left alone.
func pruneBackups(dbPath, current string, keep int) error {
	dir, base := filepath.Split(dbPath)
	if dir == "" {
		dir = "."
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("logbook: prune backups: %w", err)
	}

	var backups []backupFile
	for _, e := range entries {
		if e.Name() == filepath.Base(current) {
			continue
		}
		if at, ok := parseBackupName(base, e.Name()); ok {
			backups = append(backups, backupFile{name: e.Name(), at: at})
		}
	}
	// Newest first; ties broken by name so the order is deterministic.
	slices.SortFunc(backups, func(a, b backupFile) int {
		return cmp.Or(b.at.Compare(a.at), cmp.Compare(b.name, a.name))
	})

	var errs []error
	for _, b := range backups[min(max(keep-1, 0), len(backups)):] {
		if err := os.Remove(filepath.Join(dir, b.name)); err != nil {
			errs = append(errs, fmt.Errorf("logbook: prune backup: %w", err))
		}
	}
	return errors.Join(errs...)
}

// parseBackupName reports whether name is a backup of the logbook named
// base, <base>.bak-v<version>-<time>, and returns its time.
func parseBackupName(base, name string) (time.Time, bool) {
	rest, ok := strings.CutPrefix(name, base+".bak-v")
	if !ok {
		return time.Time{}, false
	}
	version, stamp, ok := strings.Cut(rest, "-")
	if !ok {
		return time.Time{}, false
	}
	if _, err := strconv.ParseUint(version, 10, 0); err != nil {
		return time.Time{}, false
	}
	at, err := time.Parse(backupTimeLayout, stamp)
	if err != nil {
		return time.Time{}, false
	}
	return at, true
}
