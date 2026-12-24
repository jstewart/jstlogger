package logbook

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/migrations"
)

// openTestExisting opens the logbook at path with OpenExisting and closes it
// when the test ends.
func openTestExisting(t *testing.T, path string) *SQLiteStore {
	t.Helper()
	s, err := OpenExisting(t.Context(), path, Options{StationGrid: testStationGrid})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, s.Close()) })
	return s
}

func TestOpenExistingWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	main := openTestStore(t, path)
	s := openTestExisting(t, path)
	ctx := t.Context()

	q, err := s.Add(ctx, QSO{StartUTC: queryT0, Call: "W1AW", Band: "20m", Mode: "CW", Gridsquare: "FN31"})
	require.NoError(t, err)
	require.NoError(t, s.Tag(ctx, []int64{q.ID}, "agent"))

	got, err := main.Get(ctx, q.ID)
	require.NoError(t, err)
	assert.Equal(t, []string{"agent"}, got.Tags)
	assert.True(t, got.DistanceKm.Valid, "the distance is measured from the configured station grid")
}

func TestOpenExistingMissing(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	_, err := OpenExisting(t.Context(), path, Options{})
	require.ErrorIs(t, err, fs.ErrNotExist)
	assert.NoFileExists(t, path, "nothing is created")
}

func TestOpenExistingNeverMigrates(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	db := openDBAt(t, path)
	init, err := fs.ReadFile(migrations.FS, "0001_init.sql")
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), string(init)+"; PRAGMA user_version = 1")
	require.NoError(t, err)
	before, err := os.ReadFile(path)
	require.NoError(t, err)

	_, err = OpenExisting(t.Context(), path, Options{})

	require.ErrorIs(t, err, ErrSchemaTooOld)
	assert.Equal(t, 1, userVersion(t, db))
	after, err := os.ReadFile(path)
	require.NoError(t, err)
	assert.Equal(t, before, after, "the file is untouched, not even switched to WAL")
	backups, err := filepath.Glob(path + ".bak-*")
	require.NoError(t, err)
	assert.Empty(t, backups)
}

func TestOpenExistingTooNew(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	rw := openTestStore(t, path)
	_, err := rw.DB().ExecContext(t.Context(), "PRAGMA user_version = 9999")
	require.NoError(t, err)
	_, err = OpenExisting(t.Context(), path, Options{})
	require.ErrorIs(t, err, ErrSchemaTooNew)
}

// TestWritingFromTwoPrograms writes to one logbook through two stores at
// once, as jstlogger and its MCP server do, and loses nothing.
func TestWritingFromTwoPrograms(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	ctx := t.Context()
	// Both write in a tight loop, which real programs don't, so one can
	// keep missing the moments the other lets go of the lock. On a slow
	// runner that takes seconds; a minute is enough for any.
	patient := Options{StationGrid: testStationGrid, BusyTimeout: time.Minute}
	jstlogger, err := Open(ctx, path, patient)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, jstlogger.Close()) })
	mcp, err := OpenExisting(ctx, path, patient)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, mcp.Close()) })
	stores := []*SQLiteStore{jstlogger, mcp}
	const each = 25

	var wg sync.WaitGroup
	errs := make(chan error, len(stores)*each*2)
	for i, s := range stores {
		wg.Go(func() {
			for n := range each {
				q, err := s.Add(ctx, QSO{
					StartUTC: queryT0.Add(time.Duration(i*each+n) * time.Minute),
					Call:     fmt.Sprintf("W%dA%d", i, n), Band: "20m", Mode: "CW",
				})
				if err != nil {
					errs <- err
					continue
				}
				if err := s.Tag(ctx, []int64{q.ID}, fmt.Sprintf("store-%d", i)); err != nil {
					errs <- err
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		require.NoError(t, err)
	}

	n, err := stores[0].Count(ctx, nil)
	require.NoError(t, err)
	assert.Equal(t, len(stores)*each, n)
	tags, err := stores[1].Tags(ctx)
	require.NoError(t, err)
	require.Len(t, tags, 2)
	for _, tag := range tags {
		n, err := stores[0].Count(ctx, Filter{Tags: []string{tag.Name}})
		require.NoError(t, err)
		assert.Equal(t, each, n, tag.Name)
	}
}

// watch starts s.WatchChanges, polling every millisecond, and returns a
// channel that receives each change it reports.
func watch(t *testing.T, s *SQLiteStore) <-chan struct{} {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	changes := make(chan struct{}, 100)
	done := make(chan error, 1)
	go func() { done <- s.WatchChanges(ctx, time.Millisecond, func() { changes <- struct{}{} }) }()
	t.Cleanup(func() {
		cancel()
		assert.NoError(t, <-done, "a cancelled watch is not an error")
	})
	return changes
}

// waitChange fails the test unless changes receives within a second.
func waitChange(t *testing.T, changes <-chan struct{}) {
	t.Helper()
	select {
	case <-changes:
	case <-time.After(time.Second):
		t.Fatal("no change reported")
	}
}

func TestWatchChangesSeesOtherPrograms(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	tui := openTestStore(t, path)
	agent := openTestExisting(t, path)
	changes := watch(t, tui)

	select {
	case <-changes:
		t.Fatal("a change was reported before anything was written")
	case <-time.After(20 * time.Millisecond):
	}

	q := seed(t, agent, QSO{StartUTC: queryT0, Call: "W1AW", Band: "20m", Mode: "CW"})[0]
	waitChange(t, changes)

	require.NoError(t, agent.Tag(t.Context(), []int64{q.ID}, "agent"))
	waitChange(t, changes)
}

func TestWatchChangesStopsOnError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	s, err := Open(t.Context(), path, Options{})
	require.NoError(t, err)
	require.NoError(t, s.Close())

	err = s.WatchChanges(t.Context(), time.Millisecond, func() {})
	require.Error(t, err)
}

// holdWriteLock takes s's write lock, as a long import does, and returns a
// function that lets it go.
func holdWriteLock(t *testing.T, s *SQLiteStore) func() {
	t.Helper()
	conn, err := s.db.Conn(t.Context())
	require.NoError(t, err)
	_, err = conn.ExecContext(t.Context(), "BEGIN IMMEDIATE")
	require.NoError(t, err)
	var once sync.Once
	release := func() {
		once.Do(func() {
			_, err := conn.ExecContext(context.Background(), "COMMIT")
			assert.NoError(t, err)
			assert.NoError(t, conn.Close())
		})
	}
	t.Cleanup(release)
	return release
}

func TestWritingWhileAnotherProgramWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	release := holdWriteLock(t, openTestStore(t, path))
	q := QSO{StartUTC: queryT0, Call: "W1AW", Band: "20m", Mode: "CW"}

	impatient, err := OpenExisting(t.Context(), path, Options{BusyTimeout: 50 * time.Millisecond})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, impatient.Close()) })
	_, err = impatient.Add(t.Context(), q)
	require.ErrorIs(t, err, ErrBusy, "it gave up waiting")

	patient, err := OpenExisting(t.Context(), path, Options{BusyTimeout: time.Minute})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, patient.Close()) })
	time.AfterFunc(300*time.Millisecond, release)
	_, err = patient.Add(t.Context(), q)
	require.NoError(t, err, "it waited for the other write to finish")
}

func TestBusyTimeoutPragma(t *testing.T) {
	assert.Contains(t, writePragmas(Options{}), "busy_timeout(5000)", "5 seconds unless given")
	assert.Contains(t, writePragmas(Options{BusyTimeout: 30 * time.Second}), "busy_timeout(30000)")
	assert.Contains(t, writePragmas(Options{}), "_txlock=immediate")
}
