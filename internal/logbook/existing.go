package logbook

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"time"
)

// OpenExisting opens the existing SQLite logbook at path for reading and
// writing, as Open does, but never creates, backs up or migrates it: one with
// an older schema is an error wrapping ErrSchemaTooOld, and one with a newer
// schema an error wrapping ErrSchemaTooNew. It is for a second program, such
// as the MCP server, that writes while jstlogger may have the logbook open.
func OpenExisting(ctx context.Context, path string, opts Options) (*SQLiteStore, error) {
	if _, err := os.Stat(path); err != nil {
		return nil, fmt.Errorf("logbook: open existing: %w", err)
	}
	// Opening with writePragmas switches the file to WAL, so the schema is
	// checked first, on a connection that changes nothing.
	ro, err := OpenReadOnly(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("logbook: open existing: %w", err)
	}
	if err := ro.Close(); err != nil {
		return nil, fmt.Errorf("logbook: open existing: %w", err)
	}
	dsn, err := sqliteDSN(path, writePragmas(opts))
	if err != nil {
		return nil, fmt.Errorf("logbook: open %s: %w", path, err)
	}
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("logbook: open %s: %w", path, err)
	}
	if err := checkSchema(ctx, db); err != nil {
		return nil, errors.Join(fmt.Errorf("logbook: open %s: %w", path, err), db.Close())
	}
	return &SQLiteStore{db: db, opts: opts, now: time.Now}, nil
}

// WatchChanges calls changed whenever another connection to the logbook has
// committed a change, checking every interval, until ctx is done. Another
// connection may belong to another program, such as the MCP server, or be
// another of s's own, so s's own writes are usually reported too. It returns
// nil once ctx is done, or the error that stopped it checking.
func (s *SQLiteStore) WatchChanges(ctx context.Context, every time.Duration, changed func()) (err error) {
	// data_version is per connection, so every check uses the same one.
	conn, err := s.db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("logbook: watch changes: %w", err)
	}
	defer func() {
		if cerr := conn.Close(); cerr != nil && ctx.Err() == nil {
			err = errors.Join(err, fmt.Errorf("logbook: watch changes: %w", cerr))
		}
	}()
	version := func() (int64, error) {
		var v int64
		if err := conn.QueryRowContext(ctx, "PRAGMA data_version").Scan(&v); err != nil {
			return 0, fmt.Errorf("logbook: watch changes: %w", err)
		}
		return v, nil
	}
	last, err := version()
	if err != nil {
		return err
	}
	ticker := time.NewTicker(every)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}
		v, err := version()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		if v != last {
			last = v
			changed()
		}
	}
}
