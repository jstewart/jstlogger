package eqsl

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/jstewart/jstlogger/internal/feed"
)

// DefaultURL is eQSL.cc's list of Authenticity Guaranteed members.
const DefaultURL = "https://www.eqsl.cc/qslcard/DownloadedFiles/AGMemberList.txt"

// MaxAge is how old a synced copy of the list may get before it should be
// downloaded again.
const MaxAge = 7 * 24 * time.Hour

// DefaultMaxBytes caps the size of a downloaded list, about ten times the
// list's size in 2026, so a misbehaving server cannot exhaust memory.
const DefaultMaxBytes = 16 << 20

// ErrListTooLarge reports a list longer than the syncer's limit.
var ErrListTooLarge = feed.ErrTooLarge

// Syncer downloads the eQSL AG member list into a Store.
type Syncer struct {
	// Store receives the list. It is required.
	Store *Store
	// Client makes the request; nil means http.DefaultClient.
	Client *http.Client
	// URL is the list's address; empty means DefaultURL.
	URL string
	// Now returns the current time; nil means time.Now.
	Now func() time.Time
	// MaxBytes is the longest list accepted; zero means DefaultMaxBytes.
	MaxBytes int64
}

// Result describes a completed sync.
type Result struct {
	// NotModified is true when the server reported the list unchanged and
	// the stored members were kept.
	NotModified bool
	// Members is the number of AG members stored.
	Members int
	// Skipped is the number of malformed lines ignored.
	Skipped int
}

// maxBytes returns the longest list to accept.
func (s *Syncer) maxBytes() int64 {
	if s.MaxBytes == 0 {
		return DefaultMaxBytes
	}
	return s.MaxBytes
}

// client returns the HTTP client to use.
func (s *Syncer) client() *http.Client {
	if s.Client == nil {
		return http.DefaultClient
	}
	return s.Client
}

// url returns the list address to use.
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

// members is a parsed AG member list.
type members struct {
	calls   []string
	skipped int
}

// parseMembers parses an AG member list, rejecting one with no valid
// callsigns (such as an HTML error page).
func parseMembers(r io.Reader) (members, error) {
	calls, skipped, err := Parse(r)
	if err != nil {
		return members{}, err
	}
	if len(calls) == 0 {
		return members{}, fmt.Errorf("list has no valid callsigns (%d skipped)", skipped)
	}
	return members{calls: calls, skipped: skipped}, nil
}

// syncer returns the shared syncer configured for the AG member list.
func (s *Syncer) syncer() feed.Syncer[members] {
	return feed.Syncer[members]{
		Client:   s.client(),
		URL:      s.url(),
		MaxBytes: s.maxBytes(),
		Now:      s.now,
		LastSync: s.Store.LastSync,
		Parse:    parseMembers,
		Touch:    s.Store.touch,
		Replace: func(ctx context.Context, m members, meta Meta) error {
			return s.Store.replace(ctx, m.calls, meta)
		},
	}
}

// Sync downloads the list, sending the stored ETag and Last-Modified so an
// unchanged list costs no download, and replaces the stored members with
// it. A failed download, or a response with no valid callsigns (such as an
// HTML error page), leaves the stored members and sync metadata as they
// were.
func (s *Syncer) Sync(ctx context.Context) (Result, error) {
	m, replaced, err := s.syncer().Sync(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("eqsl: sync: %w", err)
	}
	if !replaced {
		return Result{NotModified: true}, nil
	}
	return Result{Members: len(m.calls), Skipped: m.skipped}, nil
}

// SyncIfStale syncs when the list has never been synced or was last synced
// more than maxAge ago. synced reports whether a sync was attempted; when
// it is false, res is zero and err is nil unless reading the sync time
// failed.
func (s *Syncer) SyncIfStale(ctx context.Context, maxAge time.Duration) (res Result, synced bool, err error) {
	stale, err := s.syncer().Stale(ctx, maxAge)
	if err != nil {
		return Result{}, false, fmt.Errorf("eqsl: sync: %w", err)
	}
	if !stale {
		return Result{}, false, nil
	}
	res, err = s.Sync(ctx)
	return res, true, err
}
