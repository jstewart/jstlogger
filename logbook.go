package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/jstewart/jstlogger/internal/config"
	"github.com/jstewart/jstlogger/internal/logbook"
)

// openLogbook opens the logbook at the session's logbook path, creating its
// directory if needed and applying any pending migrations. The station's
// grid is used for distances when a QSO has no MY_GRIDSQUARE. Before
// migrations upgrade an existing logbook, it is backed up and the backup's
// path is printed to stderr. The caller must close the store.
func openLogbook(ctx context.Context, session config.Session, stderr io.Writer) (*logbook.SQLiteStore, error) {
	path := session.Config.Logbook.Path
	// The log is personal data, so keep the directory private.
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return nil, fmt.Errorf("opening logbook: %w", err)
	}
	store, err := logbook.Open(ctx, path, logbook.Options{
		StationGrid: session.Station.Gridsquare,
		OnBackup:    func(b logbook.Backup) { reportBackup(stderr, b) },
	})
	if err != nil {
		return nil, fmt.Errorf("opening logbook: %w", err)
	}
	return store, nil
}

// reportBackup tells the user where the pre-upgrade backup went, and warns
// when older backups could not be deleted.
func reportBackup(stderr io.Writer, b logbook.Backup) {
	printStderr(stderr, "jstlogger: backed up the logbook to %s before upgrading it\n", b.Path)
	if b.PruneErr != nil {
		printStderr(stderr, "jstlogger: warning: deleting old logbook backups: %v\n", b.PruneErr)
	}
}
