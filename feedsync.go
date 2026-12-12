package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"

	"github.com/jstewart/jstlogger/internal/config"
)

// runFeedSync opens the session's logbook, runs sync on its database,
// prints summary of the result to stdout, and closes the logbook. It backs
// the --sync-* modes that download a reference list; label names the list
// in errors, as in "syncing DXCC: ...".
func runFeedSync[R any](ctx context.Context, session config.Session, stdout, stderr io.Writer, label string,
	sync func(ctx context.Context, db *sql.DB) (R, error), summary func(R) string) error {
	store, err := openLogbook(ctx, session, stderr)
	if err != nil {
		return err
	}
	res, err := sync(ctx, store.DB())
	if err != nil {
		err = fmt.Errorf("syncing %s: %w", label, err)
	} else if _, werr := fmt.Fprintln(stdout, summary(res)); werr != nil {
		err = fmt.Errorf("syncing %s: %w", label, werr)
	}
	if cerr := store.Close(); cerr != nil {
		err = errors.Join(err, fmt.Errorf("closing logbook: %w", cerr))
	}
	return err
}

// syncInBackground runs syncIfStale and logs the outcome to logger under
// name, as in "lotw sync", with attrs giving the log attributes of a
// completed sync. report is true when the outcome should be shown to the
// user: a sync ran, and was not stopped by ctx being canceled because the
// UI exited. err is the sync's error.
func syncInBackground[R any](ctx context.Context, logger *slog.Logger, name string,
	syncIfStale func(ctx context.Context) (R, bool, error), attrs func(R) []any) (report bool, err error) {
	res, synced, err := syncIfStale(ctx)
	switch {
	case err != nil && ctx.Err() != nil && errors.Is(err, context.Canceled):
		logger.Info(name + " sync canceled")
		return false, err
	case err != nil:
		logger.Error(name+" sync", "err", err)
		return true, err
	case !synced:
		logger.Debug(name + " sync not needed")
		return false, nil
	default:
		logger.Info(name+" sync", attrs(res)...)
		return true, nil
	}
}
