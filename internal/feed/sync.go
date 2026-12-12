package feed

import (
	"context"
	"io"
	"net/http"
	"time"
)

// Syncer downloads a feed into a store, where T is the feed's parsed
// contents. Each feed's package fills one in with its own address, size
// limit, parser and store, and keeps its own Syncer type around it.
type Syncer[T any] struct {
	// Client makes the request; nil means http.DefaultClient.
	Client *http.Client
	// URL is the feed's address.
	URL string
	// MaxBytes is the longest body accepted; it must be positive.
	MaxBytes int64
	// Now returns the current time.
	Now func() time.Time
	// LastSync returns the stored copy's Meta, and false if there is none;
	// the Meta must then be zero, so the request is unconditional.
	LastSync func(ctx context.Context) (Meta, bool, error)
	// Parse reads a downloaded body. An error, such as for a body with no
	// valid entries, leaves the stored copy and its Meta as they were.
	Parse func(r io.Reader) (T, error)
	// Touch records meta for a feed the server reports unchanged, keeping
	// the stored copy.
	Touch func(ctx context.Context, meta Meta) error
	// Replace stores contents, a newly parsed feed, and records meta.
	Replace func(ctx context.Context, contents T, meta Meta) error
}

// Sync downloads the feed, sending the stored ETag and Last-Modified so an
// unchanged feed costs no download. When the server sends the feed, Sync
// parses the whole body before storing it, so a database write lock is held
// only for the write, not for the download, and returns the parsed contents
// and true. When the server reports the feed unchanged, Sync records the
// new sync time and returns the zero T and false. Errors are returned for
// the caller to add context.
func (s Syncer[T]) Sync(ctx context.Context) (T, bool, error) {
	var zero T
	// LastSync returns the zero Meta when there is no stored copy, which
	// makes the request unconditional.
	prev, _, err := s.LastSync(ctx)
	if err != nil {
		return zero, false, err
	}
	var contents T
	resp, err := Fetch(ctx, s.Client, s.URL, prev, s.MaxBytes, func(r io.Reader) error {
		var err error
		contents, err = s.Parse(r)
		return err
	})
	if err != nil {
		return zero, false, err
	}
	if resp.NotModified {
		prev.SyncedAt = s.Now().UTC()
		if err := s.Touch(ctx, prev); err != nil {
			return zero, false, err
		}
		return zero, false, nil
	}
	meta := Meta{ETag: resp.ETag, LastModified: resp.LastModified, SyncedAt: s.Now().UTC()}
	if err := s.Replace(ctx, contents, meta); err != nil {
		return zero, false, err
	}
	return contents, true, nil
}

// Stale reports whether the feed should be synced: it has never been
// synced, or was last synced more than maxAge ago. Errors are returned for
// the caller to add context.
func (s Syncer[T]) Stale(ctx context.Context, maxAge time.Duration) (bool, error) {
	meta, _, err := s.LastSync(ctx)
	if err != nil {
		return false, err
	}
	return meta.Stale(s.Now(), maxAge), nil
}
