package main

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jstewart/jstlogger/internal/config"
	"github.com/jstewart/jstlogger/internal/eqsl"
	"github.com/jstewart/jstlogger/internal/tui"
)

// eqslListURL is the address of the eQSL AG member list. Tests replace it.
var eqslListURL = eqsl.DefaultURL

// eqslDownloadTimeout bounds one download of the eQSL AG member list, which
// is a few megabytes.
const eqslDownloadTimeout = 2 * time.Minute

// newEQSLSyncer returns a syncer downloading the eQSL AG member list into
// store, through transport.
func newEQSLSyncer(store *eqsl.Store, transport http.RoundTripper) *eqsl.Syncer {
	return &eqsl.Syncer{
		Store:  store,
		Client: &http.Client{Timeout: eqslDownloadTimeout, Transport: transport},
		URL:    eqslListURL,
	}
}

// runEQSLSync opens the session's logbook, downloads the eQSL AG member list
// into it whether or not the stored copy is fresh, prints a summary to
// stdout, and closes the logbook. This is the --sync-eqsl-ag mode.
func runEQSLSync(ctx context.Context, session config.Session, stdout, stderr io.Writer) error {
	return runFeedSync(ctx, session, stdout, stderr, "eQSL",
		func(ctx context.Context, db *sql.DB) (eqsl.Result, error) {
			return newEQSLSyncer(eqsl.NewStore(db), newTransport()).Sync(ctx)
		}, eqslSummary)
}

// eqslSummary describes a completed sync in one line.
func eqslSummary(res eqsl.Result) string {
	if res.NotModified {
		return "eQSL: AG list unchanged"
	}
	s := fmt.Sprintf("eQSL: %d AG %s", res.Members, plural(res.Members, "member", "members"))
	if res.Skipped > 0 {
		s += fmt.Sprintf(" (%d %s skipped)", res.Skipped, plural(res.Skipped, "row", "rows"))
	}
	return s
}

// syncEQSLInBackground syncs the eQSL AG member list when the stored copy is
// older than eqsl.MaxAge, logs the outcome to logger, and sends it to the UI
// with send. Nothing is sent when no sync was needed, or when ctx was
// canceled because the UI exited.
func syncEQSLInBackground(ctx context.Context, s *eqsl.Syncer, logger *slog.Logger, send func(tea.Msg)) {
	report, err := syncInBackground(ctx, logger, "eqsl", func(ctx context.Context) (eqsl.Result, bool, error) {
		return s.SyncIfStale(ctx, eqsl.MaxAge)
	}, func(res eqsl.Result) []any {
		return []any{"members", res.Members, "skipped", res.Skipped, "not_modified", res.NotModified}
	})
	if report {
		send(tui.EQSLSynced{Err: err})
	}
}
