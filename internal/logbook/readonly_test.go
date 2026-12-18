package logbook

import (
	"io/fs"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/migrations"
)

// openTestReadOnly opens the logbook at path read-only and closes it when
// the test ends.
func openTestReadOnly(t *testing.T, path string) *SQLiteStore {
	t.Helper()
	s, err := OpenReadOnly(t.Context(), path)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, s.Close()) })
	return s
}

func TestOpenReadOnlyRefusesWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	rw := openTestStore(t, path)
	q := seed(t, rw, QSO{StartUTC: queryT0, Call: "W1AW", Band: "20m", Mode: "CW"})[0]
	ro := openTestReadOnly(t, path)
	ctx := t.Context()

	_, err := ro.Add(ctx, QSO{StartUTC: queryT0.Add(time.Hour), Call: "K1ABC"})
	require.Error(t, err, "Add")
	require.Error(t, ro.Update(ctx, q), "Update")
	require.Error(t, ro.Delete(ctx, q.ID), "Delete")
	require.Error(t, ro.Tag(ctx, []int64{q.ID}, "dx"), "Tag")
	_, err = ro.Import(ctx, []QSO{{StartUTC: queryT0.Add(time.Hour), Call: "K1ABC"}}, nil)
	require.Error(t, err, "Import")
	_, err = ro.DB().ExecContext(ctx, "DELETE FROM qso")
	require.ErrorContains(t, err, "readonly", "the database itself refuses")

	n, err := rw.Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, 1, n)
	got, err := rw.Get(ctx, q.ID)
	require.NoError(t, err)
	assert.Empty(t, got.Tags)
}

func TestOpenReadOnlyWhileOpenElsewhere(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	rw := openTestStore(t, path)
	ro := openTestReadOnly(t, path)
	ctx := t.Context()

	// Each sees the other's work as it happens: the reader sees new QSOs,
	// and never keeps the writer from logging.
	for i := range 5 {
		seed(t, rw, QSO{StartUTC: queryT0.Add(time.Duration(i) * time.Minute), Call: "W1AW"})
		n, err := ro.Count(ctx, nil)
		require.NoError(t, err)
		assert.Equal(t, i+1, n)
	}

	rows, err := ro.DB().QueryContext(ctx, "SELECT id FROM qso")
	require.NoError(t, err)
	require.True(t, rows.Next(), "a read is in progress")
	seed(t, rw, QSO{StartUTC: queryT0.Add(time.Hour), Call: "K1ABC"})
	require.NoError(t, rows.Close())
}

func TestOpenReadOnlyMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	_, err := OpenReadOnly(t.Context(), path)
	require.ErrorIs(t, err, fs.ErrNotExist)
	assert.NoFileExists(t, path, "a read-only open creates nothing")
}

func TestOpenReadOnlyNeverMigrates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	db := openDBAt(t, path)
	init, err := fs.ReadFile(migrations.FS, "0001_init.sql")
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), string(init)+"; PRAGMA user_version = 1")
	require.NoError(t, err)

	_, err = OpenReadOnly(t.Context(), path)

	require.ErrorIs(t, err, ErrSchemaTooOld)
	assert.Equal(t, 1, userVersion(t, db))
	backups, err := filepath.Glob(path + ".bak-*")
	require.NoError(t, err)
	assert.Empty(t, backups, "nothing is backed up either")
}

func TestOpenReadOnlyTooNew(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	rw := openTestStore(t, path)
	_, err := rw.DB().ExecContext(t.Context(), "PRAGMA user_version = 9999")
	require.NoError(t, err)
	_, err = OpenReadOnly(t.Context(), path)
	require.ErrorIs(t, err, ErrSchemaTooNew)
}
