package feed

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// Querier runs a query returning at most one row; *sql.DB and *sql.Tx are
// both Queriers.
type Querier interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Execer runs a statement; *sql.DB and *sql.Tx are both Execers.
type Execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// MetaTable reads and writes a feed's Meta in a database table holding at
// most one row, with id 1 and etag, last_modified and synced_at columns. A
// missing row means the feed has never been synced.
type MetaTable struct {
	load, save string
}

// NewMetaTable returns a MetaTable on table. The name is written into the
// queries as is, so it must be a constant, never outside input.
func NewMetaTable(table string) MetaTable {
	return MetaTable{
		load: "SELECT etag, last_modified, synced_at FROM " + table + " WHERE id = 1",
		save: "INSERT INTO " + table + ` (id, etag, last_modified, synced_at) VALUES (1, ?, ?, ?)
	ON CONFLICT (id) DO UPDATE SET
		etag = excluded.etag, last_modified = excluded.last_modified, synced_at = excluded.synced_at`,
	}
}

// Load returns the stored Meta, and false if the feed has never been
// synced. Errors are returned for the caller to add context.
func (t MetaTable) Load(ctx context.Context, q Querier) (Meta, bool, error) {
	var m Meta
	var syncedAt string
	err := q.QueryRowContext(ctx, t.load).Scan(&m.ETag, &m.LastModified, &syncedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Meta{}, false, nil
	}
	if err != nil {
		return Meta{}, false, err
	}
	if m.SyncedAt, err = ParseTime(syncedAt); err != nil {
		return Meta{}, false, err
	}
	return m, true, nil
}

// Save stores m, writing the row if there is none and replacing it
// otherwise. Errors are returned for the caller to add context.
func (t MetaTable) Save(ctx context.Context, e Execer, m Meta) error {
	_, err := e.ExecContext(ctx, t.save, m.ETag, m.LastModified, FormatTime(m.SyncedAt))
	return err
}

// InTx runs fn in a transaction on db, committing if it succeeds and
// rolling back otherwise.
func InTx(ctx context.Context, db *sql.DB, fn func(tx *sql.Tx) error) (err error) {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() {
		if err != nil {
			// A cancelled context has already rolled the transaction back.
			if rerr := tx.Rollback(); rerr != nil && !errors.Is(rerr, sql.ErrTxDone) {
				err = errors.Join(err, fmt.Errorf("rollback: %w", rerr))
			}
		}
	}()
	if err := fn(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}
