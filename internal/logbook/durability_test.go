package logbook

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// These tests check that a save interrupted by a full disk, a read-only
// file, a cancelled context or a crash neither corrupts the logbook nor
// stores part of the save.

// singleConn limits s to one connection, so that connection pragmas and
// hooks apply to every statement the store runs, and calls fn with that
// connection's hook registry.
func singleConn(t *testing.T, s *SQLiteStore, fn func(h sqlite.HookRegisterer)) {
	t.Helper()
	s.db.SetMaxOpenConns(1)
	conn, err := s.db.Conn(t.Context())
	require.NoError(t, err)
	defer func() { require.NoError(t, conn.Close()) }()
	require.NoError(t, conn.Raw(func(dc any) error {
		h, ok := dc.(sqlite.HookRegisterer)
		if !ok {
			return fmt.Errorf("driver connection %T registers no hooks", dc)
		}
		fn(h)
		return nil
	}))
}

// fillDisk makes s behave as if its disk were full: further writes that
// need a new database page fail with SQLITE_FULL.
func fillDisk(t *testing.T, s *SQLiteStore) {
	t.Helper()
	ctx := t.Context()
	// max_page_count is per connection, so keep to one connection.
	s.db.SetMaxOpenConns(1)
	var pages int
	require.NoError(t, s.db.QueryRowContext(ctx, "PRAGMA page_count").Scan(&pages))
	_, err := s.db.ExecContext(ctx, fmt.Sprintf("PRAGMA max_page_count = %d", pages))
	require.NoError(t, err)
}

// bigQSO returns importQSO(call, i) with a comment too large to fit in the
// pages a small logbook already has.
func bigQSO(call string, i int) QSO {
	q := importQSO(call, i)
	q.Comment = strings.Repeat("x", 64*1024)
	return q
}

// requireDiskFullError checks that err reports the full disk and nothing
// about a failed rollback, which SQLite does by itself on SQLITE_FULL.
func requireDiskFullError(t *testing.T, err error) {
	t.Helper()
	require.Error(t, err)
	assert.Contains(t, err.Error(), "full")
	assert.NotContains(t, err.Error(), "rollback")
	sqliteErr, ok := errors.AsType[*sqlite.Error](err)
	require.True(t, ok, "error %v wraps no *sqlite.Error", err)
	assert.Equal(t, sqlite3.SQLITE_FULL, sqliteErr.Code()&0xff)
}

func TestSQLiteStoreAddDiskFull(t *testing.T) {
	s := newTestStore(t)
	fillDisk(t, s)

	_, err := s.Add(t.Context(), bigQSO("W1AW", 0))

	requireDiskFullError(t, err)
	for _, table := range []string{"qso", "qso_adif_field", "tag", "qso_tag"} {
		assert.Equal(t, 0, countRows(t, s, table), "table %s", table)
	}
}

func TestSQLiteStoreImportDiskFull(t *testing.T) {
	s := newTestStore(t)
	ctx := t.Context()
	_, err := s.Add(ctx, importQSO("K1ABC", 0))
	require.NoError(t, err)
	fillDisk(t, s)

	qsos := []QSO{importQSO("W1AW", 1), importQSO("G4ABC", 2), bigQSO("DL1ABC", 3), importQSO("JA1ABC", 4)}
	_, err = s.Import(ctx, qsos, []string{"batch"})

	requireDiskFullError(t, err)
	assert.Equal(t, 1, countRows(t, s, "qso"))
	assert.Equal(t, 0, countRows(t, s, "tag"))
}

func TestSQLiteStoreUpdateDiskFull(t *testing.T) {
	s := newTestStore(t)
	ctx := t.Context()
	stored, err := s.Add(ctx, fullQSO())
	require.NoError(t, err)
	fillDisk(t, s)

	changed := stored
	changed.Comment = strings.Repeat("x", 64*1024)
	changed.Tags = []string{"new"}
	err = s.Update(ctx, changed)

	requireDiskFullError(t, err)
	got, err := s.Get(ctx, stored.ID)
	require.NoError(t, err)
	assert.Equal(t, stored, got)
}

func TestSQLiteStoreReadOnlyFile(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes do not make a file read-only on Windows")
	}
	if os.Geteuid() == 0 {
		t.Skip("root can write to a read-only file")
	}
	ctx := t.Context()
	path := filepath.Join(t.TempDir(), "logbook.db")
	writable, err := Open(ctx, path, Options{StationGrid: testStationGrid})
	require.NoError(t, err)
	stored, err := writable.Add(ctx, fullQSO())
	require.NoError(t, err)
	require.NoError(t, writable.Close())
	require.NoError(t, os.Chmod(path, 0o444))
	// Let t.TempDir's cleanup, which runs after this, remove the file.
	t.Cleanup(func() { assert.NoError(t, os.Chmod(path, 0o644)) })

	s := openTestStore(t, path)

	changed := stored
	changed.Comment = "changed"
	_, addErr := s.Add(ctx, importQSO("W1AW", 0))
	_, importErr := s.Import(ctx, []QSO{importQSO("G4ABC", 1)}, []string{"batch"})
	for name, err := range map[string]error{
		"add":    addErr,
		"update": s.Update(ctx, changed),
		"tag":    s.Tag(ctx, []int64{stored.ID}, "new"),
		"import": importErr,
		"delete": s.Delete(ctx, stored.ID),
	} {
		assert.ErrorContains(t, err, "readonly", name)
	}

	assert.Equal(t, 1, countRows(t, s, "qso"))
	got, err := s.Get(ctx, stored.ID)
	require.NoError(t, err)
	assert.Equal(t, stored, got)
}

func TestSQLiteStoreImportCancelledMidway(t *testing.T) {
	s := newTestStore(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	inserts := 0
	singleConn(t, s, func(h sqlite.HookRegisterer) {
		h.RegisterPreUpdateHook(func(d sqlite.SQLitePreUpdateData) {
			if d.TableName != "qso" {
				return
			}
			// Cancel as the second QSO is inserted, after the first is in.
			if inserts++; inserts == 2 {
				cancel()
			}
		})
	})

	qsos := []QSO{importQSO("W1AW", 0), importQSO("G4ABC", 1), importQSO("DL1ABC", 2), importQSO("JA1ABC", 3)}
	_, err := s.Import(ctx, qsos, []string{"batch"})

	require.ErrorIs(t, err, context.Canceled)
	assert.GreaterOrEqual(t, inserts, 2, "the import was not cancelled midway")
	for _, table := range []string{"qso", "tag", "qso_tag"} {
		assert.Equal(t, 0, countRows(t, s, table), "table %s", table)
	}
}

func TestSQLiteStoreImportCancelledBeforehand(t *testing.T) {
	s := newTestStore(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	_, err := s.Import(ctx, []QSO{importQSO("W1AW", 0), importQSO("G4ABC", 1)}, nil)

	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, 0, countRows(t, s, "qso"))
}

func TestSQLiteStoreCrashBeforeCommitLosesOnlyTheTransaction(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "logbook.db")
	s := openTestStore(t, path)
	ctx := t.Context()
	_, err := s.Add(ctx, importQSO("K1ABC", 0))
	require.NoError(t, err)

	tx, err := s.db.BeginTx(ctx, nil)
	require.NoError(t, err)
	defer func() { assert.NoError(t, rollback(tx, nil)) }()
	// A small page cache makes SQLite spill the uncommitted pages into
	// the WAL file, as a large import would.
	_, err = tx.ExecContext(ctx, "PRAGMA cache_size = 1")
	require.NoError(t, err)
	now := s.now()
	for i := range 50 {
		q, err := prepare(bigQSO("W1AW", i+1), testStationGrid)
		require.NoError(t, err)
		q.UUID = newUUID()
		q.CreatedAt, q.UpdatedAt = now, now
		_, err = insertQSO(ctx, tx, q)
		require.NoError(t, err)
	}

	// Copy the files as a crash would leave them, with the transaction
	// still open. The shared-memory index is rebuilt from the WAL.
	crashed := filepath.Join(t.TempDir(), "logbook.db")
	copyFile(t, path, crashed)
	copyFile(t, path+"-wal", crashed+"-wal")
	info, err := os.Stat(crashed + "-wal")
	require.NoError(t, err)
	require.Greater(t, info.Size(), int64(50*64*1024), "the uncommitted QSOs did not reach the WAL")

	recovered := openTestStore(t, crashed)
	assert.Equal(t, 1, countRows(t, recovered, "qso"))
	var check string
	require.NoError(t, recovered.db.QueryRowContext(ctx, "PRAGMA integrity_check").Scan(&check))
	assert.Equal(t, "ok", check)
}

// copyFile copies the file at from to to.
func copyFile(t *testing.T, from, to string) {
	t.Helper()
	src, err := os.Open(from)
	require.NoError(t, err)
	defer func() { assert.NoError(t, src.Close()) }()
	dst, err := os.Create(to)
	require.NoError(t, err)
	_, err = io.Copy(dst, src)
	require.NoError(t, err)
	require.NoError(t, dst.Close())
}

func TestSQLiteStoreAddReturnsQSOEvenIfCancelledDuringCommit(t *testing.T) {
	s := newTestStore(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	// Cancel the context as the transaction commits: Add must not then
	// fail to read back a QSO it stored, or the user would save it again.
	singleConn(t, s, func(h sqlite.HookRegisterer) {
		h.RegisterCommitHook(func() int32 {
			cancel()
			return 0
		})
	})

	added, err := s.Add(ctx, fullQSO())

	require.NoError(t, err)
	assert.Equal(t, 1, countRows(t, s, "qso"))
	got, err := s.Get(t.Context(), added.ID)
	require.NoError(t, err)
	assert.Equal(t, got, added)
}

func TestSQLiteStoreAddStoresNothingIfReadBackFails(t *testing.T) {
	s := newTestStore(t)
	ctx := t.Context()
	// Store a start time the read-back cannot parse.
	_, err := s.db.ExecContext(ctx, `CREATE TRIGGER garble_start AFTER INSERT ON qso
		BEGIN UPDATE qso SET start_utc = 'garbled' WHERE id = NEW.id; END`)
	require.NoError(t, err)

	_, err = s.Add(ctx, fullQSO())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "start_utc")
	for _, table := range []string{"qso", "qso_adif_field", "qso_confirmation", "tag", "qso_tag"} {
		assert.Equal(t, 0, countRows(t, s, table), "table %s", table)
	}
}
