package lotw

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/jstewart/jstlogger/internal/feed"
)

// DefaultURL is the ARRL's LoTW user activity feed.
const DefaultURL = "https://lotw.arrl.org/lotw-user-activity.csv"

// MaxAge is how old a synced copy of the feed may get before it should be
// downloaded again.
const MaxAge = 7 * 24 * time.Hour

// DefaultMaxBytes caps the size of a downloaded feed, about ten times the
// feed's size in 2026, so a misbehaving server cannot exhaust memory.
const DefaultMaxBytes = 64 << 20

// ErrFeedTooLarge reports a feed longer than the syncer's limit.
var ErrFeedTooLarge = feed.ErrTooLarge

// Syncer downloads the LoTW activity feed into a Store.
type Syncer struct {
	// Store receives the feed. It is required.
	Store *Store
	// Client makes the request; nil means http.DefaultClient.
	Client *http.Client
	// URL is the feed's address; empty means DefaultURL.
	URL string
	// Now returns the current time; nil means time.Now.
	Now func() time.Time
	// MaxBytes is the longest feed accepted; zero means DefaultMaxBytes.
	MaxBytes int64
}

// maxBytes returns the longest feed to accept.
func (s *Syncer) maxBytes() int64 {
	if s.MaxBytes == 0 {
		return DefaultMaxBytes
	}
	return s.MaxBytes
}

// Result describes a completed sync.
type Result struct {
	// NotModified is true when the server reported the feed unchanged and
	// the stored users were kept.
	NotModified bool
	// Users is the number of users stored.
	Users int
	// Skipped is the number of malformed feed rows ignored.
	Skipped int
}

// client returns the HTTP client to use.
func (s *Syncer) client() *http.Client {
	if s.Client == nil {
		return http.DefaultClient
	}
	return s.Client
}

// url returns the feed address to use.
func (s *Syncer) url() string {
	if s.URL == "" {
		return DefaultURL
	}
	return s.URL
}

// now returns the current time.
func (s *Syncer) now() time.Time {
	if s.Now == nil {
		return time.Now()
	}
	return s.Now()
}

// activity is a parsed user activity feed.
type activity struct {
	users   []User
	skipped int
}

// parseActivity parses a user activity feed, rejecting one with no valid
// rows (such as an HTML error page).
func parseActivity(r io.Reader) (activity, error) {
	users, skipped, err := Parse(r)
	if err != nil {
		return activity{}, err
	}
	if len(users) == 0 {
		return activity{}, fmt.Errorf("feed has no valid rows (%d skipped)", skipped)
	}
	return activity{users: users, skipped: skipped}, nil
}

// syncer returns the shared syncer configured for the activity feed.
func (s *Syncer) syncer() feed.Syncer[activity] {
	return feed.Syncer[activity]{
		Client:   s.client(),
		URL:      s.url(),
		MaxBytes: s.maxBytes(),
		Now:      s.now,
		LastSync: s.Store.LastSync,
		Parse:    parseActivity,
		Touch:    s.Store.touch,
		Replace: func(ctx context.Context, a activity, meta Meta) error {
			return s.Store.replace(ctx, a.users, meta)
		},
	}
}

// Sync downloads the feed, sending the stored ETag and Last-Modified so an
// unchanged feed costs no download, and replaces the stored users with it.
// A failed download, or a response with no valid rows (such as an HTML
// error page), leaves the stored users and sync metadata as they were.
func (s *Syncer) Sync(ctx context.Context) (Result, error) {
	a, replaced, err := s.syncer().Sync(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("lotw: sync: %w", err)
	}
	if !replaced {
		return Result{NotModified: true}, nil
	}
	return Result{Users: len(a.users), Skipped: a.skipped}, nil
}

// SyncIfStale syncs when the feed has never been synced or was last synced
// more than maxAge ago. synced reports whether a sync was attempted; when
// it is false, res is zero and err is nil unless reading the sync time
// failed.
func (s *Syncer) SyncIfStale(ctx context.Context, maxAge time.Duration) (res Result, synced bool, err error) {
	stale, err := s.syncer().Stale(ctx, maxAge)
	if err != nil {
		return Result{}, false, fmt.Errorf("lotw: sync: %w", err)
	}
	if !stale {
		return Result{}, false, nil
	}
	res, err = s.Sync(ctx)
	return res, true, err
}
