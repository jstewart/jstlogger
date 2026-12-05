//go:build !windows

package main

import (
	"bytes"
	"context"
	"log/slog"
	"os"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"jstlogger/internal/config"
	"jstlogger/internal/logbook"
)

// TestRunQuitsCleanlyOnSignal checks that SIGHUP (the terminal closing),
// SIGTERM and SIGINT cancel the context run passes to the TUI rather than
// killing the process, so run closes the logbook and exits 0.
//
// It signals the whole test process, so neither it nor its subtests may
// call t.Parallel: a signal would reach every run waiting at the time.
func TestRunQuitsCleanlyOnSignal(t *testing.T) {
	for _, sig := range []syscall.Signal{syscall.SIGHUP, syscall.SIGTERM, syscall.SIGINT} {
		t.Run(sig.String(), func(t *testing.T) {
			started := make(chan struct{})
			cancelled := false
			orig := runTUI
			runTUI = func(ctx context.Context, _ config.Session, _ logbook.Store, _ *slog.Logger) error {
				close(started)
				select {
				case <-ctx.Done():
					cancelled = true
				case <-time.After(5 * time.Second):
				}
				return nil
			}
			t.Cleanup(func() { runTUI = orig })

			vars := map[string]string{"XDG_CONFIG_HOME": t.TempDir(), "XDG_DATA_HOME": t.TempDir()}
			var stdout, stderr bytes.Buffer
			code := make(chan int, 1)
			go func() { code <- run([]string{"-c", writeConfig(t, validConfig)}, env(vars), &stdout, &stderr) }()

			<-started
			require.NoError(t, syscall.Kill(os.Getpid(), sig))
			select {
			case c := <-code:
				assert.Equal(t, exitOK, c, stderr.String())
			case <-time.After(10 * time.Second):
				t.Fatal("run did not return after the signal")
			}
			assert.True(t, cancelled, "the TUI's context was not cancelled by %v", sig)
		})
	}
}
