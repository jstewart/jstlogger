package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/config"
)

// testSession returns a session whose logbook is a fresh file under
// t.TempDir().
func testSession(t *testing.T) config.Session {
	t.Helper()
	var s config.Session
	s.Config.Logbook.Path = filepath.Join(t.TempDir(), "logbook.db")
	return s
}

// failWriter fails every write.
type failWriter struct{}

func (failWriter) Write([]byte) (int, error) { return 0, errors.New("disk full") }

func TestRunFeedSync(t *testing.T) {
	var stdout, stderr strings.Builder
	var gotDB *sql.DB

	err := runFeedSync(t.Context(), testSession(t), &stdout, &stderr, "Test",
		func(_ context.Context, db *sql.DB) (int, error) {
			gotDB = db
			return 3, nil
		},
		func(n int) string { return fmt.Sprintf("Test: %d items", n) })

	require.NoError(t, err)
	assert.NotNil(t, gotDB, "the sync runs on the session's logbook")
	assert.Equal(t, "Test: 3 items\n", stdout.String())
}

func TestRunFeedSyncErrors(t *testing.T) {
	errSync := errors.New("server down")
	tests := []struct {
		name    string
		sync    error
		stdout  io.Writer
		wantErr string
	}{
		{"sync fails", errSync, &strings.Builder{}, "syncing Test: server down"},
		{"summary write fails", nil, failWriter{}, "syncing Test: disk full"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := runFeedSync(t.Context(), testSession(t), tt.stdout, &strings.Builder{}, "Test",
				func(context.Context, *sql.DB) (int, error) { return 0, tt.sync },
				func(int) string { return "summary" })

			require.Error(t, err)
			assert.Equal(t, tt.wantErr, err.Error())
			if sb, ok := tt.stdout.(*strings.Builder); ok {
				assert.Empty(t, sb.String(), "a failed sync prints no summary")
			}
		})
	}
}

func TestRunFeedSyncOpenError(t *testing.T) {
	s := testSession(t)
	// A directory where the logbook file should be cannot be opened.
	s.Config.Logbook.Path = t.TempDir()
	called := false

	err := runFeedSync(t.Context(), s, &strings.Builder{}, &strings.Builder{}, "Test",
		func(context.Context, *sql.DB) (int, error) {
			called = true
			return 0, nil
		},
		func(int) string { return "" })

	require.Error(t, err)
	assert.Contains(t, err.Error(), "opening logbook")
	assert.False(t, called)
}

func TestSyncInBackground(t *testing.T) {
	errSync := errors.New("server down")
	tests := []struct {
		name       string
		res        int
		synced     bool
		err        error
		cancel     bool
		wantReport bool
		wantErr    error
		wantLog    []string
		notLog     []string
	}{
		{
			name: "synced", res: 7, synced: true, wantReport: true,
			wantLog: []string{`level=INFO msg="test sync" items=7`},
		},
		{
			name: "not needed", synced: false,
			wantLog: []string{`level=DEBUG msg="test sync not needed"`},
		},
		{
			name: "failed", err: errSync, wantReport: true, wantErr: errSync,
			wantLog: []string{`level=ERROR msg="test sync" err="server down"`},
		},
		{
			name: "canceled", err: fmt.Errorf("sync: %w", context.Canceled), cancel: true, wantErr: context.Canceled,
			wantLog: []string{`level=INFO msg="test sync canceled"`}, notLog: []string{"level=ERROR"},
		},
		{
			name: "canceled error while running", err: context.Canceled, wantReport: true, wantErr: context.Canceled,
			wantLog: []string{"level=ERROR"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(t.Context())
			if tt.cancel {
				cancel()
			} else {
				defer cancel()
			}
			var log strings.Builder

			report, err := syncInBackground(ctx, logTo(&log), "test",
				func(context.Context) (int, bool, error) { return tt.res, tt.synced, tt.err },
				func(n int) []any { return []any{"items", n} })

			assert.Equal(t, tt.wantReport, report)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else {
				require.NoError(t, err)
			}
			for _, want := range tt.wantLog {
				assert.Contains(t, log.String(), want)
			}
			for _, not := range tt.notLog {
				assert.NotContains(t, log.String(), not)
			}
		})
	}
}
