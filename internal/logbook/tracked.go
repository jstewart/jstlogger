package logbook

import (
	"context"
	"errors"
	"fmt"
	"sync"
)

// ErrClosing is returned by a WriteTracker's write methods once Wait has
// been called: the logbook is about to close, so the write is refused
// rather than raced against the close.
var ErrClosing = errors.New("logbook: closing, write refused")

// WriteTracker is a Store that counts its in-flight writes so that, before
// the logbook closes, the caller can wait for them to finish (each commits
// or rolls back) rather than cut them off. Reads pass straight through.
type WriteTracker struct {
	Store

	// mu guards closed and orders wg.Add before wg.Wait.
	mu     sync.Mutex
	closed bool
	wg     sync.WaitGroup
}

// TrackWrites returns a WriteTracker that passes calls on to s.
func TrackWrites(s Store) *WriteTracker {
	return &WriteTracker{Store: s}
}

// Wait stops the tracker accepting writes, then blocks until every write
// already in flight has returned. Writes that start after Wait has been
// called fail with ErrClosing without reaching the store. Wait may be
// called more than once.
func (t *WriteTracker) Wait() {
	t.mu.Lock()
	t.closed = true
	t.mu.Unlock()
	t.wg.Wait()
}

// begin registers a write, or returns ErrClosing once Wait has been
// called. A nil error must be paired with a call to t.wg.Done.
func (t *WriteTracker) begin(method string) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.closed {
		return fmt.Errorf("%s: %w", method, ErrClosing)
	}
	t.wg.Add(1)
	return nil
}

// Add stores a new QSO, as Store.Add, unless the tracker is closing.
func (t *WriteTracker) Add(ctx context.Context, q QSO) (QSO, error) {
	if err := t.begin("add qso"); err != nil {
		return QSO{}, err
	}
	defer t.wg.Done()
	return t.Store.Add(ctx, q)
}

// Update replaces a stored QSO, as Store.Update, unless the tracker is
// closing.
func (t *WriteTracker) Update(ctx context.Context, q QSO) error {
	if err := t.begin("update qso"); err != nil {
		return err
	}
	defer t.wg.Done()
	return t.Store.Update(ctx, q)
}

// Delete removes a QSO, as Store.Delete, unless the tracker is closing.
func (t *WriteTracker) Delete(ctx context.Context, id int64) error {
	if err := t.begin("delete qso"); err != nil {
		return err
	}
	defer t.wg.Done()
	return t.Store.Delete(ctx, id)
}

// DeleteMany removes QSOs, as Store.DeleteMany, unless the tracker is
// closing.
func (t *WriteTracker) DeleteMany(ctx context.Context, ids []int64) error {
	if err := t.begin("delete qsos"); err != nil {
		return err
	}
	defer t.wg.Done()
	return t.Store.DeleteMany(ctx, ids)
}

// Tag tags QSOs, as Store.Tag, unless the tracker is closing.
func (t *WriteTracker) Tag(ctx context.Context, qsoIDs []int64, tags ...string) error {
	if err := t.begin("tag qsos"); err != nil {
		return err
	}
	defer t.wg.Done()
	return t.Store.Tag(ctx, qsoIDs, tags...)
}

// Untag removes tags from QSOs, as Store.Untag, unless the tracker is
// closing.
func (t *WriteTracker) Untag(ctx context.Context, qsoIDs []int64, tags ...string) error {
	if err := t.begin("untag qsos"); err != nil {
		return err
	}
	defer t.wg.Done()
	return t.Store.Untag(ctx, qsoIDs, tags...)
}

// Import stores QSOs, as Store.Import, unless the tracker is closing.
func (t *WriteTracker) Import(ctx context.Context, qsos []QSO, tags []string) (ImportResult, error) {
	if err := t.begin("import qsos"); err != nil {
		return ImportResult{}, err
	}
	defer t.wg.Done()
	return t.Store.Import(ctx, qsos, tags)
}

// ImportFile stores QSOs read from a file, as Store.ImportFile, unless the
// tracker is closing.
func (t *WriteTracker) ImportFile(ctx context.Context, qsos []QSO, tags []string) (ImportResult, error) {
	if err := t.begin("import qsos"); err != nil {
		return ImportResult{}, err
	}
	defer t.wg.Done()
	return t.Store.ImportFile(ctx, qsos, tags)
}
