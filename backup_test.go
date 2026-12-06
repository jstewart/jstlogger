package main

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/logbook"
)

// backupTestTime is the clock reading the --backup tests use.
var backupTestTime = time.Date(2026, 11, 29, 21, 0, 0, 0, time.UTC)

// backupConfig writes a valid config whose logbook, holding one QSO, lives
// in a fresh temp directory, fixes the backup clock, and returns the config
// path and the logbook path.
func backupConfig(t *testing.T) (cfg, db string) {
	t.Helper()
	db = filepath.Join(t.TempDir(), "logbook.db")
	store, err := logbook.Open(t.Context(), db, logbook.Options{})
	require.NoError(t, err)
	_, err = store.Add(t.Context(), logbook.QSO{Call: "K1ABC", StationCallsign: "W1AW", StartUTC: backupTestTime, Band: "20m", Mode: "SSB"})
	require.NoError(t, err)
	require.NoError(t, store.Close())

	old := backupNow
	backupNow = func() time.Time { return backupTestTime }
	t.Cleanup(func() { backupNow = old })
	return writeConfig(t, validConfig+logbookSection(db)), db
}

// requireBackupOf checks that path is an owner-only copy of the logbook
// backupConfig made. Windows has no Unix file modes, so there it checks
// only the copy.
func requireBackupOf(t *testing.T, path string) {
	t.Helper()
	info, err := os.Stat(path)
	require.NoError(t, err)
	if runtime.GOOS != "windows" {
		assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	}
	store, err := logbook.Open(t.Context(), path, logbook.Options{})
	require.NoError(t, err)
	defer func() { require.NoError(t, store.Close()) }()
	page, err := store.List(t.Context(), logbook.Filter{}, logbook.PageRequest{})
	require.NoError(t, err)
	require.Len(t, page.QSOs, 1)
	assert.Equal(t, "K1ABC", page.QSOs[0].Call)
}

func TestBackupNextToLogbook(t *testing.T) {
	cfg, db := backupConfig(t)

	r := runMode(t, cfg, "--backup")

	require.Equal(t, 0, r.code, r.stderr)
	want := db + ".backup-20261129T210000Z"
	requireBackupOf(t, want)
	assert.Equal(t, "jstlogger: backed up the logbook to "+want+"\n", r.stderr)
	assert.Empty(t, r.stdout)
}

func TestBackupToFile(t *testing.T) {
	cfg, _ := backupConfig(t)
	dest := filepath.Join(t.TempDir(), "my-backup.db")

	r := runMode(t, cfg, "--backup", dest)

	require.Equal(t, 0, r.code, r.stderr)
	requireBackupOf(t, dest)
	assert.Contains(t, r.stderr, "backed up the logbook to "+dest)
}

func TestBackupIntoDirectory(t *testing.T) {
	cfg, _ := backupConfig(t)
	dir := t.TempDir()

	r := runMode(t, cfg, "--backup", dir)

	require.Equal(t, 0, r.code, r.stderr)
	requireBackupOf(t, filepath.Join(dir, "logbook.db.backup-20261129T210000Z"))
}

func TestBackupTargetExists(t *testing.T) {
	cfg, _ := backupConfig(t)
	dest := filepath.Join(t.TempDir(), "my-backup.db")
	require.NoError(t, os.WriteFile(dest, []byte("earlier backup"), 0o600))

	r := runMode(t, cfg, "--backup", dest)

	assert.Equal(t, 1, r.code)
	assert.Contains(t, r.stderr, "jstlogger: logbook: back up")
	body, err := os.ReadFile(dest)
	require.NoError(t, err)
	assert.Equal(t, "earlier backup", string(body))
}

func TestBackupMissingLogbook(t *testing.T) {
	cfg := logbookConfig(t)

	r := runMode(t, cfg, "--backup")

	assert.Equal(t, 1, r.code)
	assert.Contains(t, r.stderr, notExistMessage(t))
}

// notExistMessage returns how the operating system words a missing file,
// such as "no such file or directory".
func notExistMessage(t *testing.T) string {
	t.Helper()
	_, err := os.Open(filepath.Join(t.TempDir(), "missing"))
	var pathErr *os.PathError
	require.ErrorAs(t, err, &pathErr)
	return pathErr.Err.Error()
}

func TestBackupArgumentErrors(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantStderr string
	}{
		{name: "two paths", args: []string{"--backup", "a.db", "b.db"}, wantStderr: `unexpected argument "b.db"`},
		{name: "path without backup", args: []string{"a.db"}, wantStderr: `unexpected argument "a.db"`},
		{name: "standard output", args: []string{"--backup", "-"}, wantStderr: "--backup can't write to standard output"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := invoke(t, nil, nil, tt.args...)
			assert.Equal(t, 2, r.code)
			assert.Contains(t, r.stderr, tt.wantStderr)
			assert.False(t, r.tuiCalled)
		})
	}
}

func TestRunHelpDescribesBackup(t *testing.T) {
	r := invoke(t, nil, nil, "--help")
	assert.Equal(t, 0, r.code)
	assert.Contains(t, r.stderr, "--backup")
	assert.Contains(t, r.stderr, "[path]")
}
