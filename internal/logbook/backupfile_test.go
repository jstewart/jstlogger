package logbook

import (
	"database/sql"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// rowCount returns the number of rows in table a of the database at path.
func rowCount(t *testing.T, path string) int {
	t.Helper()
	var n int
	require.NoError(t, openDBAt(t, path).QueryRowContext(t.Context(), "SELECT count(*) FROM a").Scan(&n))
	return n
}

func TestOnDemandBackupPath(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 11, 29, 16, 0, 0, 0, time.FixedZone("EST", -5*60*60))

	got := OnDemandBackupPath(filepath.Join(dir, "logbook.db"), at)

	assert.Equal(t, filepath.Join(dir, "logbook.db.backup-20261129T210000Z"), got)
}

func TestOnDemandBackupsAreNotPruned(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "logbook.db")
	onDemand := filepath.Base(OnDemandBackupPath(path, backupTestTime.Add(-time.Hour)))
	touch(t, filepath.Join(dir, onDemand))
	db := seedBackupDB(t, path)

	b, err := backupDB(t.Context(), db, path, 3, backupTestTime)

	require.NoError(t, err)
	require.NoError(t, pruneBackups(path, b.Path, 1))
	assert.FileExists(t, filepath.Join(dir, onDemand), "pre-upgrade pruning must leave on-demand backups alone")
}

func TestBackupFileCopiesContents(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "logbook.db")
	seedBackupDB(t, path)
	dest := filepath.Join(dir, "copy.db")

	require.NoError(t, BackupFile(t.Context(), path, dest))

	assert.Equal(t, 2, rowCount(t, dest))
	assert.Equal(t, 3, userVersion(t, openDBAt(t, dest)), "backup keeps the schema version")
}

func TestBackupFileIncludesWALWhileOpen(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "logbook.db")
	// Another process, such as a running jstlogger, has the logbook open in
	// WAL mode, with recent changes not yet checkpointed into the main file.
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=journal_mode(WAL)&_pragma=wal_autocheckpoint(0)")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	_, err = db.ExecContext(t.Context(), "CREATE TABLE a (x INTEGER); INSERT INTO a (x) VALUES (1), (2), (3)")
	require.NoError(t, err)
	require.FileExists(t, path+"-wal")
	dest := filepath.Join(dir, "copy.db")

	require.NoError(t, BackupFile(t.Context(), path, dest))

	assert.Equal(t, 3, rowCount(t, dest))
	assert.NoFileExists(t, dest+"-wal", "the backup is a single self-contained file")
}

func TestBackupFileIsOwnerOnly(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes are not meaningful on Windows")
	}
	dir := t.TempDir()
	path := filepath.Join(dir, "logbook.db")
	seedBackupDB(t, path)
	dest := filepath.Join(dir, "copy.db")

	require.NoError(t, BackupFile(t.Context(), path, dest))

	info, err := os.Stat(dest)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

func TestBackupFileLeavesLogbookUnchanged(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "logbook.db")
	seedBackupDB(t, path)

	require.NoError(t, BackupFile(t.Context(), path, filepath.Join(dir, "copy.db")))

	assert.Equal(t, 3, userVersion(t, openDBAt(t, path)), "backing up must not migrate the logbook")
	assert.Equal(t, []string{"copy.db", "logbook.db"}, dirNames(t, dir), "no pre-upgrade backup is made")
}

func TestBackupFileMissingLogbook(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "logbook.db")
	dest := filepath.Join(dir, "copy.db")

	err := BackupFile(t.Context(), path, dest)

	require.ErrorIs(t, err, fs.ErrNotExist)
	assert.Contains(t, err.Error(), "logbook: back up")
	assert.Empty(t, dirNames(t, dir), "neither a logbook nor a backup is created")
}

func TestBackupFileTargetExists(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "logbook.db")
	seedBackupDB(t, path)
	dest := filepath.Join(dir, "copy.db")
	require.NoError(t, os.WriteFile(dest, []byte("earlier backup"), 0o600))

	err := BackupFile(t.Context(), path, dest)

	require.ErrorIs(t, err, fs.ErrExist)
	body, readErr := os.ReadFile(dest)
	require.NoError(t, readErr)
	assert.Equal(t, "earlier backup", string(body), "an existing file must not be overwritten")
}

func TestBackupFileNotADatabase(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "logbook.db")
	require.NoError(t, os.WriteFile(path, []byte("this is not a SQLite database, just some text"), 0o600))
	dest := filepath.Join(dir, "copy.db")

	err := BackupFile(t.Context(), path, dest)

	require.Error(t, err)
	assert.NoFileExists(t, dest, "a failed backup leaves no file behind")
}

func TestBackupFileLeavesNoJournalFiles(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "logbook.db")
	// A logbook jstlogger made and closed: in WAL mode, with no -wal or
	// -shm file left beside it.
	store, err := Open(t.Context(), path, Options{})
	require.NoError(t, err)
	require.NoError(t, store.Close())
	require.Equal(t, []string{"logbook.db"}, dirNames(t, dir))

	require.NoError(t, BackupFile(t.Context(), path, filepath.Join(dir, "copy.db")))

	assert.Equal(t, []string{"copy.db", "logbook.db"}, dirNames(t, dir),
		"backing up a closed logbook must not leave -wal or -shm files behind")
}
