package feed

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// memStore is an in-memory store for a feed of strings, recording what a
// Syncer writes to it.
type memStore struct {
	meta     Meta
	ok       bool
	contents string
	touched  int
	replaced int
	loadErr  error
	writeErr error
}

func (m *memStore) lastSync(context.Context) (Meta, bool, error) {
	return m.meta, m.ok, m.loadErr
}

func (m *memStore) touch(_ context.Context, meta Meta) error {
	if m.writeErr != nil {
		return m.writeErr
	}
	m.touched++
	m.meta, m.ok = meta, true
	return nil
}

func (m *memStore) replace(_ context.Context, contents string, meta Meta) error {
	if m.writeErr != nil {
		return m.writeErr
	}
	m.replaced++
	m.contents, m.meta, m.ok = contents, meta, true
	return nil
}

// errEmpty is what parseText reports for an empty body.
var errEmpty = errors.New("empty body")

// parseText reads the whole body, rejecting an empty one.
func parseText(r io.Reader) (string, error) {
	b, err := io.ReadAll(r)
	if err != nil {
		return "", err
	}
	if len(b) == 0 {
		return "", errEmpty
	}
	return string(b), nil
}

// syncNow is the fixed clock of a test syncer.
var syncNow = time.Date(2026, 11, 9, 12, 30, 0, 0, time.FixedZone("EST", -5*3600))

// newSyncer returns a Syncer for the feed served by f into st.
func newSyncer(t *testing.T, f *fakeServer, st *memStore) Syncer[string] {
	t.Helper()
	client, url := serve(t, f)
	return Syncer[string]{
		Client:   client,
		URL:      url,
		MaxBytes: 1 << 20,
		Now:      func() time.Time { return syncNow },
		LastSync: st.lastSync,
		Parse:    parseText,
		Touch:    st.touch,
		Replace:  st.replace,
	}
}

func TestSyncerReplaces(t *testing.T) {
	f := &fakeServer{body: "hello", etag: `"v2"`, lastModified: "Mon, 09 Nov 2026 09:00:00 GMT"}
	st := &memStore{}

	got, replaced, err := newSyncer(t, f, st).Sync(t.Context())

	require.NoError(t, err)
	assert.True(t, replaced)
	assert.Equal(t, "hello", got)
	assert.Equal(t, "hello", st.contents)
	assert.Equal(t, Meta{ETag: `"v2"`, LastModified: "Mon, 09 Nov 2026 09:00:00 GMT", SyncedAt: syncNow.UTC()}, st.meta)
	assert.Equal(t, time.UTC, st.meta.SyncedAt.Location())
	assert.Zero(t, st.touched)
}

func TestSyncerNotModifiedTouches(t *testing.T) {
	f := &fakeServer{status: http.StatusNotModified}
	st := &memStore{meta: synced, ok: true, contents: "old"}

	got, replaced, err := newSyncer(t, f, st).Sync(t.Context())

	require.NoError(t, err)
	assert.False(t, replaced)
	assert.Empty(t, got)
	assert.Equal(t, `"v1"`, f.ifNoneMatch, "the stored validators are sent")
	assert.Equal(t, 1, st.touched)
	assert.Zero(t, st.replaced)
	assert.Equal(t, "old", st.contents)
	want := synced
	want.SyncedAt = syncNow.UTC()
	assert.Equal(t, want, st.meta, "only the sync time moves")
}

func TestSyncerParseErrorKeepsStore(t *testing.T) {
	f := &fakeServer{body: ""}
	st := &memStore{meta: synced, ok: true, contents: "old"}

	_, _, err := newSyncer(t, f, st).Sync(t.Context())

	require.ErrorIs(t, err, errEmpty)
	assert.Zero(t, st.replaced)
	assert.Zero(t, st.touched)
	assert.Equal(t, synced, st.meta)
}

func TestSyncerErrors(t *testing.T) {
	errStore := errors.New("store failed")
	tests := []struct {
		name  string
		f     *fakeServer
		store *memStore
	}{
		{"last sync", &fakeServer{body: "x"}, &memStore{loadErr: errStore}},
		{"replace", &fakeServer{body: "x"}, &memStore{writeErr: errStore}},
		{"touch", &fakeServer{status: http.StatusNotModified}, &memStore{meta: synced, ok: true, writeErr: errStore}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, replaced, err := newSyncer(t, tt.f, tt.store).Sync(t.Context())

			require.ErrorIs(t, err, errStore)
			assert.False(t, replaced)
		})
	}
}

func TestSyncerFetchError(t *testing.T) {
	f := &fakeServer{status: http.StatusInternalServerError}
	st := &memStore{}

	_, _, err := newSyncer(t, f, st).Sync(t.Context())

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unexpected status")
	assert.False(t, st.ok)
}

func TestSyncerStale(t *testing.T) {
	maxAge := 7 * 24 * time.Hour
	tests := []struct {
		name  string
		store *memStore
		want  bool
	}{
		{"never synced", &memStore{}, true},
		{"fresh", &memStore{meta: Meta{SyncedAt: syncNow.Add(-time.Hour)}, ok: true}, false},
		{"old", &memStore{meta: Meta{SyncedAt: syncNow.Add(-maxAge - time.Second)}, ok: true}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stale, err := newSyncer(t, &fakeServer{}, tt.store).Stale(t.Context(), maxAge)

			require.NoError(t, err)
			assert.Equal(t, tt.want, stale)
		})
	}
}

func TestSyncerStaleError(t *testing.T) {
	errStore := errors.New("store failed")

	_, err := newSyncer(t, &fakeServer{}, &memStore{loadErr: errStore}).Stale(t.Context(), time.Hour)

	require.ErrorIs(t, err, errStore)
}
