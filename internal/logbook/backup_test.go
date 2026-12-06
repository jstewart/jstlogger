package logbook

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// backupTestTime is the clock reading the backup tests use.
var backupTestTime = time.Date(2026, 11, 29, 21, 0, 0, 0, time.UTC)

// openDBAt opens a bare SQLite database file at path, with no migrations
// applied, and closes it when the test ends.
func openDBAt(t *testing.T, path string) *sql.DB {
	t.Helper()
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })
	require.NoError(t, db.PingContext(t.Context()))
	return db
}

// seedBackupDB creates a database at path with one table holding two rows.
func seedBackupDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	db := openDBAt(t, path)
	_, err := db.ExecContext(t.Context(),
		"CREATE TABLE a (x INTEGER); INSERT INTO a (x) VALUES (1), (2); PRAGMA user_version = 3")
	require.NoError(t, err)
	return db
}

// touch creates an empty file at path.
func touch(t *testing.T, path string) {
	t.Helper()
	require.NoError(t, os.WriteFile(path, nil, 0o600))
}

// dirNames returns the names of the entries in dir, sorted.
func dirNames(t *testing.T, dir string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	names := make([]string, 0, len(entries))
	for _, e := range entries {
		names = append(names, e.Name())
	}
	slices.Sort(names)
	return names
}

func TestBackupPath(t *testing.T) {
	dir := t.TempDir()
	at := time.Date(2026, 11, 29, 16, 0, 0, 0, time.FixedZone("EST", -5*60*60))

	got := backupPath(filepath.Join(dir, "logbook.db"), 7, at)

	assert.Equal(t, filepath.Join(dir, "logbook.db.bak-v7-20261129T210000Z"), got)
}

func TestBackupDBCopiesContents(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "logbook.db")
	db := seedBackupDB(t, path)

	b, err := backupDB(t.Context(), db, path, 3, backupTestTime)

	require.NoError(t, err)
	require.NoError(t, b.PruneErr)
	assert.Equal(t, filepath.Join(dir, "logbook.db.bak-v3-20261129T210000Z"), b.Path)
	copied := openDBAt(t, b.Path)
	var xs []int
	rows, err := copied.QueryContext(t.Context(), "SELECT x FROM a ORDER BY x")
	require.NoError(t, err)
	for rows.Next() {
		var x int
		require.NoError(t, rows.Scan(&x))
		xs = append(xs, x)
	}
	require.NoError(t, rows.Err())
	require.NoError(t, rows.Close())
	assert.Equal(t, []int{1, 2}, xs)
	assert.Equal(t, 3, userVersion(t, copied), "backup keeps the old schema version")
}

func TestBackupDBIsOwnerOnly(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes are not meaningful on Windows")
	}
	path := filepath.Join(t.TempDir(), "logbook.db")
	db := seedBackupDB(t, path)

	b, err := backupDB(t.Context(), db, path, 3, backupTestTime)

	require.NoError(t, err)
	info, err := os.Stat(b.Path)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())
}

func TestBackupDBTargetExists(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	db := seedBackupDB(t, path)
	target := backupPath(path, 3, backupTestTime)
	require.NoError(t, os.WriteFile(target, []byte("earlier backup"), 0o600))

	_, err := backupDB(t.Context(), db, path, 3, backupTestTime)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "logbook: back up")
	body, readErr := os.ReadFile(target)
	require.NoError(t, readErr)
	assert.Equal(t, "earlier backup", string(body), "an existing file must not be overwritten")
}

func TestBackupDBPrunesOldBackups(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "logbook.db")
	db := seedBackupDB(t, path)
	// Six earlier backups across two schema versions, named so that sorting
	// by name would disagree with sorting by time.
	old := []string{
		"logbook.db.bak-v9-20260101T000000Z",
		"logbook.db.bak-v1-20260201T000000Z",
		"logbook.db.bak-v2-20260301T000000Z",
		"logbook.db.bak-v2-20260401T000000Z",
		"logbook.db.bak-v1-20260501T000000Z",
		"logbook.db.bak-v2-20260601T000000Z",
	}
	unrelated := []string{
		"logbook.db.bak-v1-notatime",
		"logbook.db.bak",
		"other.db.bak-v1-20250101T000000Z",
		"notes.txt",
	}
	for _, name := range slices.Concat(old, unrelated) {
		touch(t, filepath.Join(dir, name))
	}

	b, err := backupDB(t.Context(), db, path, 3, backupTestTime)

	require.NoError(t, err)
	require.NoError(t, b.PruneErr)
	want := slices.Concat(unrelated, []string{
		"logbook.db",
		"logbook.db.bak-v2-20260401T000000Z",
		"logbook.db.bak-v1-20260501T000000Z",
		"logbook.db.bak-v2-20260601T000000Z",
		"logbook.db.bak-v3-20261129T210000Z",
		"logbook.db.bak-v2-20260301T000000Z",
	})
	slices.Sort(want)
	got := slices.DeleteFunc(dirNames(t, dir), func(n string) bool {
		return n == "logbook.db-wal" || n == "logbook.db-shm" || n == "logbook.db-journal"
	})
	assert.Equal(t, want, got)
}

func TestBackupDBKeepsNewBackupAfterClockSkew(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "logbook.db")
	db := seedBackupDB(t, path)
	// The clock went backwards: every earlier backup looks newer.
	for i := range keepBackups {
		touch(t, filepath.Join(dir, fmt.Sprintf("logbook.db.bak-v2-2027010%dT000000Z", i+1)))
	}

	b, err := backupDB(t.Context(), db, path, 3, backupTestTime)

	require.NoError(t, err)
	require.NoError(t, b.PruneErr)
	assert.FileExists(t, b.Path, "the backup just made must survive pruning")
	backups, err := filepath.Glob(path + ".bak-v*")
	require.NoError(t, err)
	assert.Len(t, backups, keepBackups)
	assert.NoFileExists(t, filepath.Join(dir, "logbook.db.bak-v2-20270101T000000Z"), "the oldest earlier backup is pruned")
}

func TestBackupDBReportsPruneError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "logbook.db")
	db := seedBackupDB(t, path)
	// The oldest backup is a non-empty directory, which os.Remove cannot
	// delete, even as root.
	stuck := filepath.Join(dir, "logbook.db.bak-v1-20250101T000000Z")
	require.NoError(t, os.Mkdir(stuck, 0o700))
	touch(t, filepath.Join(stuck, "keep"))
	for i := range keepBackups {
		touch(t, backupPath(path, 2, backupTestTime.AddDate(0, 0, -1-i)))
	}

	b, err := backupDB(t.Context(), db, path, 3, backupTestTime)

	require.NoError(t, err, "a prune failure must not fail the backup")
	require.Error(t, b.PruneErr)
	assert.Contains(t, b.PruneErr.Error(), filepath.Base(stuck))
	assert.FileExists(t, b.Path)
	assert.DirExists(t, stuck)
	assert.NoFileExists(t, backupPath(path, 2, backupTestTime.AddDate(0, 0, -keepBackups)),
		"other old backups are still pruned")
}

func TestIsFreshDB(t *testing.T) {
	tests := []struct {
		name  string
		setup string
		want  bool
	}{
		{"empty", "", true},
		{"has table", "CREATE TABLE a (x INTEGER)", false},
		{"has version", "PRAGMA user_version = 1", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db := openRawDB(t)
			if tt.setup != "" {
				_, err := db.ExecContext(t.Context(), tt.setup)
				require.NoError(t, err)
			}

			got, err := isFreshDB(t.Context(), db)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}
