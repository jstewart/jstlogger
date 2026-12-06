package main

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"time"

	"github.com/jstewart/jstlogger/internal/config"
	"github.com/jstewart/jstlogger/internal/logbook"
)

// backupNow returns the time stamped in a --backup file's default name.
// Tests replace it.
var backupNow = time.Now

// runBackup copies the session's logbook to dest, the path given to
// --backup, and prints where the copy went to stderr. An empty dest puts
// the copy next to the logbook, and a directory puts it in that directory,
// both under the default name. The logbook is not opened for writing or
// migrated, so this is safe while jstlogger is running.
func runBackup(ctx context.Context, session config.Session, dest string, stderr io.Writer) error {
	db := session.Config.Logbook.Path
	name := logbook.OnDemandBackupPath(db, backupNow())
	switch info, err := os.Stat(dest); {
	case dest == "":
		dest = name
	case err == nil && info.IsDir():
		dest = filepath.Join(dest, filepath.Base(name))
	}
	if err := logbook.BackupFile(ctx, db, dest); err != nil {
		return err
	}
	printStderr(stderr, "jstlogger: backed up the logbook to %s\n", dest)
	return nil
}
