package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log/slog"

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

// runMCP serves the session's logbook, opened read-only, to the MCP client
// on stdin and stdout until the client closes stdin or ctx is cancelled.
// Only protocol messages go to stdout; warnings go to stderr. The logbook is
// never created or migrated. This is the --mcp mode.
func runMCP(ctx context.Context, session config.Session, stdin io.ReadCloser, stdout, stderr io.Writer) (err error) {
	store, err := openLogbookReadOnly(ctx, session.Config.Logbook.Path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := store.Close(); cerr != nil {
			err = errors.Join(err, fmt.Errorf("closing logbook: %w", cerr))
		}
	}()
	logger := slog.New(slog.NewTextHandler(stderr, &slog.HandlerOptions{Level: slog.LevelWarn}))
	srv := mcpserver.New(mcpserver.Config{
		Version: version,
		Logbook: store,
		DXCC:    loadDXCCTable(ctx, dxcc.NewStore(store.DB()), logger),
		LoTW:    lotw.NewStore(store.DB()),
		EQSL:    eqsl.NewStore(store.DB()),
	})
	err = srv.Run(ctx, &mcp.IOTransport{Reader: stdin, Writer: nopWriteCloser{stdout}})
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
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return nil, fmt.Errorf("there is no logbook yet; start jstlogger once to create it: %w", err)
	case errors.Is(err, logbook.ErrSchemaTooOld):
		return nil, fmt.Errorf("the logbook needs upgrading; start jstlogger once to upgrade it: %w", err)
	case err != nil:
		return nil, fmt.Errorf("opening logbook: %w", err)
	}
	return store, nil
}
