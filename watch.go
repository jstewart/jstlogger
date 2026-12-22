package main

import (
	"context"
	"log/slog"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jstewart/jstlogger/internal/logbook"
	"github.com/jstewart/jstlogger/internal/tui"
)

// watchEvery is how often the UI checks whether another program, such as
// the MCP server, changed the logbook.
const watchEvery = 2 * time.Second

// watchLogbook sends tui.LogbookChanged whenever the logbook changes,
// checking every interval, until ctx is done, so the UI shows what other
// programs write. The UI's own writes are reported too, which only reloads
// what it shows. When watching fails, it logs why and stops; the UI keeps
// working, but no longer sees other programs' changes until it restarts.
func watchLogbook(ctx context.Context, store *logbook.SQLiteStore, every time.Duration, logger *slog.Logger, send func(tea.Msg)) {
	err := store.WatchChanges(ctx, every, func() { send(tui.LogbookChanged{}) })
	if err != nil {
		logger.Warn("watching the logbook for other programs' changes", "err", err)
	}
}
