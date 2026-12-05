package main

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/config"
	"github.com/jstewart/jstlogger/internal/logbook"
	"github.com/jstewart/jstlogger/migrations"
)

func TestOpenLogbookCreatesDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "dir", "logbook.db")
	session := config.Session{Config: config.Config{Logbook: config.Logbook{Path: path}}}

	store, err := openLogbook(context.Background(), session, io.Discard)
	require.NoError(t, err)
	require.NoError(t, store.Close())

	assert.FileExists(t, path)
}

func TestOpenLogbookUsesStationGrid(t *testing.T) {
	session := config.Session{
		Station: config.Station{Gridsquare: "FN31pr"},
		Config:  config.Config{Logbook: config.Logbook{Path: filepath.Join(t.TempDir(), "logbook.db")}},
	}
	store, err := openLogbook(context.Background(), session, io.Discard)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, store.Close()) })

	q, err := store.Add(context.Background(), logbook.QSO{
		StartUTC:   time.Date(2026, 10, 28, 14, 42, 0, 0, time.UTC),
		Call:       "G4ABC",
		Gridsquare: "JO01",
	})
	require.NoError(t, err)

	require.True(t, q.DistanceKm.Valid, "distance should be computed from the station grid")
	assert.InDelta(t, 5489, q.DistanceKm.V, 50)
	assert.Empty(t, q.MyGridsquare, "the station grid must not be stored on the QSO")
}

// createV1Logbook writes a logbook at schema version 1, so opening it has
// migrations to apply.
func createV1Logbook(t *testing.T, path string) {
	t.Helper()
	init, err := fs.ReadFile(migrations.FS, "0001_init.sql")
	require.NoError(t, err)
	db, err := sql.Open("sqlite", "file:"+path)
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), string(init))
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), "PRAGMA user_version = 1")
	require.NoError(t, err)
	require.NoError(t, db.Close())
}

func TestOpenLogbookReportsBackup(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	createV1Logbook(t, path)
	session := config.Session{Config: config.Config{Logbook: config.Logbook{Path: path}}}
	var stderr bytes.Buffer

	store, err := openLogbook(t.Context(), session, &stderr)
	require.NoError(t, err)
	require.NoError(t, store.Close())

	backups, err := filepath.Glob(path + ".bak-v1-*")
	require.NoError(t, err)
	require.Len(t, backups, 1)
	assert.Equal(t, "jstlogger: backed up the logbook to "+backups[0]+" before upgrading it\n", stderr.String())
}

func TestReportBackupWarnsWhenPruneFails(t *testing.T) {
	var stderr bytes.Buffer
	reportBackup(&stderr, logbook.Backup{Path: "/x/logbook.db.bak-v1-20261129T210000Z", PruneErr: errors.New("boom")})
	assert.Equal(t, "jstlogger: backed up the logbook to /x/logbook.db.bak-v1-20261129T210000Z before upgrading it\n"+
		"jstlogger: warning: deleting old logbook backups: boom\n", stderr.String())
}

func TestOpenLogbookQuietWithoutBackup(t *testing.T) {
	session := config.Session{Config: config.Config{Logbook: config.Logbook{Path: filepath.Join(t.TempDir(), "logbook.db")}}}
	var stderr bytes.Buffer

	store, err := openLogbook(t.Context(), session, &stderr)
	require.NoError(t, err)
	require.NoError(t, store.Close())

	assert.Empty(t, stderr.String(), "a new logbook is not backed up")
}

func TestOpenLogbookError(t *testing.T) {
	dir := t.TempDir()
	// A file where the directory should be makes the logbook unopenable.
	blocker := filepath.Join(dir, "jstlogger")
	require.NoError(t, os.WriteFile(blocker, nil, 0o644))
	session := config.Session{Config: config.Config{Logbook: config.Logbook{Path: filepath.Join(blocker, "logbook.db")}}}

	_, err := openLogbook(context.Background(), session, io.Discard)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "opening logbook")
}
