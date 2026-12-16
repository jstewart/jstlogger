package logbook

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// hookStore is a Store whose write methods and Get call hook with the
// method's name and return its error. Its other methods panic.
type hookStore struct {
	Store
	hook func(method string) error
}

func (s hookStore) Add(_ context.Context, q QSO) (QSO, error) { return q, s.hook("Add") }
func (s hookStore) Get(_ context.Context, id int64) (QSO, error) {
	return QSO{ID: id}, s.hook("Get")
}
func (s hookStore) Update(context.Context, QSO) error             { return s.hook("Update") }
func (s hookStore) Delete(context.Context, int64) error           { return s.hook("Delete") }
func (s hookStore) DeleteMany(context.Context, []int64) error     { return s.hook("DeleteMany") }
func (s hookStore) Tag(context.Context, []int64, ...string) error { return s.hook("Tag") }
func (s hookStore) Untag(context.Context, []int64, ...string) error {
	return s.hook("Untag")
}
func (s hookStore) Import(context.Context, []QSO, []string) (ImportResult, error) {
	return ImportResult{Added: 1}, s.hook("Import")
}
func (s hookStore) ImportFile(context.Context, []QSO, []string) (ImportResult, error) {
	return ImportResult{Added: 1}, s.hook("ImportFile")
}

// writeCalls calls each write method of s, returning its error.
var writeCalls = map[string]func(ctx context.Context, s Store) error{
	"Add": func(ctx context.Context, s Store) error {
		_, err := s.Add(ctx, QSO{})
		return err
	},
	"Update":     func(ctx context.Context, s Store) error { return s.Update(ctx, QSO{ID: 1}) },
	"Delete":     func(ctx context.Context, s Store) error { return s.Delete(ctx, 1) },
	"DeleteMany": func(ctx context.Context, s Store) error { return s.DeleteMany(ctx, []int64{1}) },
	"Tag":        func(ctx context.Context, s Store) error { return s.Tag(ctx, []int64{1}, "x") },
	"Untag":      func(ctx context.Context, s Store) error { return s.Untag(ctx, []int64{1}, "x") },
	"Import": func(ctx context.Context, s Store) error {
		_, err := s.Import(ctx, []QSO{{}}, nil)
		return err
	},
	"ImportFile": func(ctx context.Context, s Store) error {
		_, err := s.ImportFile(ctx, []QSO{{}}, nil)
		return err
	},
}

func TestWriteTrackerWaitBlocksOnInFlightWrites(t *testing.T) {
	for name, call := range writeCalls {
		t.Run(name, func(t *testing.T) {
			started, release := make(chan struct{}), make(chan struct{})
			tr := TrackWrites(hookStore{hook: func(string) error {
				close(started)
				<-release
				return nil
			}})
			writeDone := make(chan error, 1)
			go func() { writeDone <- call(t.Context(), tr) }()
			<-started

			waited := make(chan struct{})
			go func() {
				tr.Wait()
				close(waited)
			}()
			select {
			case <-waited:
				require.Fail(t, "Wait returned while a write was in flight")
			case <-time.After(50 * time.Millisecond):
			}

			close(release)
			select {
			case <-waited:
			case <-time.After(5 * time.Second):
				require.Fail(t, "Wait did not return after the write finished")
			}
			require.NoError(t, <-writeDone)
		})
	}
}

func TestWriteTrackerWaitWithoutWrites(t *testing.T) {
	tr := TrackWrites(hookStore{})
	done := make(chan struct{})
	go func() {
		tr.Wait()
		tr.Wait()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		require.Fail(t, "Wait blocked with no writes in flight")
	}
}

func TestWriteTrackerRefusesWritesAfterWait(t *testing.T) {
	for name, call := range writeCalls {
		t.Run(name, func(t *testing.T) {
			called := false
			tr := TrackWrites(hookStore{hook: func(string) error {
				called = true
				return nil
			}})
			tr.Wait()
			err := call(t.Context(), tr)
			require.ErrorIs(t, err, ErrClosing)
			assert.False(t, called, "write reached the store after Wait")
		})
	}
}

func TestWriteTrackerPassesThrough(t *testing.T) {
	errStore := errors.New("store failed")
	for name, call := range writeCalls {
		t.Run(name, func(t *testing.T) {
			var got string
			tr := TrackWrites(hookStore{hook: func(method string) error {
				got = method
				return errStore
			}})
			require.ErrorIs(t, call(t.Context(), tr), errStore)
			assert.Equal(t, name, got)
		})
	}

	t.Run("results", func(t *testing.T) {
		tr := TrackWrites(hookStore{hook: func(string) error { return nil }})
		q, err := tr.Add(t.Context(), QSO{Call: "W1AW"})
		require.NoError(t, err)
		assert.Equal(t, "W1AW", q.Call)
		res, err := tr.Import(t.Context(), nil, nil)
		require.NoError(t, err)
		assert.Equal(t, 1, res.Added)
	})

	t.Run("reads", func(t *testing.T) {
		tr := TrackWrites(hookStore{hook: func(string) error { return nil }})
		tr.Wait()
		// Reads are not tracked, so they still work after Wait.
		q, err := tr.Get(t.Context(), 7)
		require.NoError(t, err)
		assert.Equal(t, int64(7), q.ID)
	})
}
