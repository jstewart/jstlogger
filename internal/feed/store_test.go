package feed

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	_ "modernc.org/sqlite"
)

// newMetaDB opens a database under t.TempDir() holding a test_sync table
// shaped like the app's feed sync tables, and closes it when the test ends.
func newMetaDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", filepath.Join(t.TempDir(), "feed.db"))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, db.Close()) })
	_, err = db.ExecContext(t.Context(), `CREATE TABLE test_sync (
		id            INTEGER PRIMARY KEY CHECK (id = 1),
		etag          TEXT    NOT NULL DEFAULT '',
		last_modified TEXT    NOT NULL DEFAULT '',
		synced_at     TEXT    NOT NULL
	)`)
	require.NoError(t, err)
	return db
}

func TestMetaTableNeverSynced(t *testing.T) {
	db := newMetaDB(t)

	m, ok, err := NewMetaTable("test_sync").Load(t.Context(), db)

	require.NoError(t, err)
	assert.False(t, ok)
	assert.Equal(t, Meta{}, m)
}

func TestMetaTableSaveAndLoad(t *testing.T) {
	db := newMetaDB(t)
	tbl := NewMetaTable("test_sync")
	ctx := t.Context()

	require.NoError(t, tbl.Save(ctx, db, synced))
	m, ok, err := tbl.Load(ctx, db)
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, synced, m)

	later := Meta{ETag: `"v2"`, SyncedAt: synced.SyncedAt.Add(time.Hour)}
	require.NoError(t, tbl.Save(ctx, db, later), "a second save replaces the row")
	m, ok, err = tbl.Load(ctx, db)
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, later, m)
}

func TestMetaTableLoadBadTime(t *testing.T) {
	db := newMetaDB(t)
	_, err := db.ExecContext(t.Context(), "INSERT INTO test_sync (id, synced_at) VALUES (1, 'yesterday')")
	require.NoError(t, err)

	_, _, err = NewMetaTable("test_sync").Load(t.Context(), db)

	require.Error(t, err)
}

func TestMetaTableMissingTable(t *testing.T) {
	db := newMetaDB(t)
	tbl := NewMetaTable("no_such_table")

	_, _, err := tbl.Load(t.Context(), db)
	require.Error(t, err)
	require.Error(t, tbl.Save(t.Context(), db, synced))
}

func TestInTxCommits(t *testing.T) {
	db := newMetaDB(t)
	tbl := NewMetaTable("test_sync")
	ctx := t.Context()

	require.NoError(t, InTx(ctx, db, func(tx *sql.Tx) error { return tbl.Save(ctx, tx, synced) }))

	_, ok, err := tbl.Load(ctx, db)
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestInTxRollsBack(t *testing.T) {
	db := newMetaDB(t)
	tbl := NewMetaTable("test_sync")
	ctx := t.Context()
	errBoom := errors.New("boom")

	err := InTx(ctx, db, func(tx *sql.Tx) error {
		require.NoError(t, tbl.Save(ctx, tx, synced))
		return errBoom
	})

	require.ErrorIs(t, err, errBoom)
	_, ok, err := tbl.Load(ctx, db)
	require.NoError(t, err)
	assert.False(t, ok, "the failed transaction's write is rolled back")
}

func TestInTxCancelledContext(t *testing.T) {
	db := newMetaDB(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	err := InTx(ctx, db, func(*sql.Tx) error { return nil })

	require.ErrorIs(t, err, context.Canceled)
}
