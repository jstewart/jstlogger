package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/jstewart/jstlogger/internal/config"
	"github.com/jstewart/jstlogger/internal/dxcc"
	"github.com/jstewart/jstlogger/internal/eqsl"
	"github.com/jstewart/jstlogger/internal/logbook"
	"github.com/jstewart/jstlogger/internal/lotw"
	"github.com/jstewart/jstlogger/internal/mcpserver"
)

// nopWriteCloser is a writer whose Close does nothing.
type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }

// runMCP serves the session's logbook to the MCP client on stdin and stdout
// until the client closes stdin or ctx is cancelled. Only protocol messages
// go to stdout; warnings go to stderr. The logbook is never created or
// migrated. Without write, it is opened read-only, and the server only reads;
// this is the --mcp mode. With write, the server also logs, edits and tags
// QSOs, from the session's station profiles; this is --mcp --mcp-write.
func runMCP(ctx context.Context, session config.Session, write bool, stdin io.ReadCloser, stdout, stderr io.Writer) (err error) {
	open := openLogbookReadOnly
	if write {
		open = func(ctx context.Context, path string) (*logbook.SQLiteStore, error) {
			return openLogbookExisting(ctx, path, session.Station.Gridsquare)
		}
	}
	store, err := open(ctx, session.Config.Logbook.Path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := store.Close(); cerr != nil {
			err = errors.Join(err, fmt.Errorf("closing logbook: %w", cerr))
		}
	}()
	logger := slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	cfg := mcpserver.Config{
		Version: version,
		Logbook: store,
		DXCC:    loadDXCCTable(ctx, dxcc.NewStore(store.DB()), logger),
		LoTW:    lotw.NewStore(store.DB()),
		EQSL:    eqsl.NewStore(store.DB()),
	}
	if write {
		cfg.Writer, cfg.Stations = store, stationProfiles(session)
	}
	err = mcpserver.New(cfg).Run(ctx, &mcp.IOTransport{Reader: stdin, Writer: nopWriteCloser{stdout}})
	if err != nil && ctx.Err() == nil {
		return fmt.Errorf("MCP server: %w", err)
	}
	// Being told to stop is a normal way to end.
	return nil
}

// openLogbookReadOnly opens the logbook at path read-only, explaining what to
// do when jstlogger itself has to create or upgrade it first. The caller must
// close the store.
func openLogbookReadOnly(ctx context.Context, path string) (*logbook.SQLiteStore, error) {
	store, err := logbook.OpenReadOnly(ctx, path)
	if err != nil {
		return nil, explainNotReady(err)
	}
	return store, nil
}

// mcpBusyTimeout is how long the MCP server's writes wait for jstlogger's,
// such as a big import, to finish. An agent can wait longer than a person
// at the keyboard, and failing means its change didn't happen.
const mcpBusyTimeout = 30 * time.Second

// openLogbookExisting opens the logbook at path for writing, as
// openLogbookReadOnly opens it for reading, measuring distances from
// stationGrid when a QSO has no MY_GRIDSQUARE. The caller must close the
// store.
func openLogbookExisting(ctx context.Context, path, stationGrid string) (*logbook.SQLiteStore, error) {
	store, err := logbook.OpenExisting(ctx, path, logbook.Options{StationGrid: stationGrid, BusyTimeout: mcpBusyTimeout})
	if err != nil {
		return nil, explainNotReady(err)
	}
	return store, nil
}

// explainNotReady returns err, from opening the logbook, explaining what to do
// when jstlogger itself has to create or upgrade it first.
func explainNotReady(err error) error {
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return fmt.Errorf("there is no logbook yet; start jstlogger once to create it: %w", err)
	case errors.Is(err, logbook.ErrSchemaTooOld):
		return fmt.Errorf("the logbook needs upgrading; start jstlogger once to upgrade it: %w", err)
	}
	return fmt.Errorf("opening logbook: %w", err)
}
