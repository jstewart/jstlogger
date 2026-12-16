//go:build !windows

package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"syscall"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/config"
	"github.com/jstewart/jstlogger/internal/logbook"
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
				require.Fail(t, "run did not return after the signal")
			}
			assert.True(t, cancelled, "the TUI's context was not cancelled by %v", sig)
		})
	}
}

// stuckRunEnv, set in the environment of a child process running
// TestRunSecondSignalKills, makes the child run a TUI that never quits.
const stuckRunEnv = "JSTLOGGER_TEST_STUCK_RUN"

// TestRunSecondSignalKills checks that once a signal has asked run to
// quit, a second one kills a process that is slow to stop, as it would
// without jstlogger's signal handling. It signals a child process, since
// the signal kills the process that receives it.
func TestRunSecondSignalKills(t *testing.T) {
	if os.Getenv(stuckRunEnv) == "1" {
		runStuck(t)
		return
	}
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestRunSecondSignalKills$")
	cmd.Env = append(os.Environ(), stuckRunEnv+"=1")
	out, err := cmd.StdoutPipe()
	require.NoError(t, err)
	require.NoError(t, cmd.Start())
	lines := bufio.NewScanner(out)
	waitFor := func(want string) {
		t.Helper()
		for lines.Scan() {
			if lines.Text() == want {
				return
			}
		}
		require.Fail(t, "the child exited early", "before printing %q", want)
	}

	waitFor("started")
	require.NoError(t, cmd.Process.Signal(syscall.SIGTERM))
	waitFor("cancelled")

	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	// The default behavior comes back just after the context is
	// cancelled, so signal until the child dies.
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	deadline := time.After(10 * time.Second)
	for {
		select {
		case err := <-done:
			exitErr, ok := errors.AsType[*exec.ExitError](err)
			require.True(t, ok, "the child exited with %v", err)
			status, ok := exitErr.Sys().(syscall.WaitStatus)
			require.True(t, ok)
			assert.True(t, status.Signaled(), "the child was not killed by the signal: %v", err)
			assert.Equal(t, syscall.SIGTERM, status.Signal())
			return
		case <-tick.C:
			// The child may have died since the last tick.
			_ = cmd.Process.Signal(syscall.SIGTERM)
		case <-deadline:
			require.NoError(t, cmd.Process.Kill())
			require.Fail(t, "a second SIGTERM did not kill the child")
		}
	}
}

// runStuck is the child side of TestRunSecondSignalKills: it calls run
// with a TUI that reports when it starts and when its context is
// cancelled, then keeps running, as a slow shutdown would.
func runStuck(t *testing.T) {
	runTUI = func(ctx context.Context, _ config.Session, _ logbook.Store, _ *slog.Logger) error {
		fmt.Println("started")
		<-ctx.Done()
		fmt.Println("cancelled")
		time.Sleep(time.Minute)
		return nil
	}
	vars := map[string]string{"XDG_CONFIG_HOME": t.TempDir(), "XDG_DATA_HOME": t.TempDir()}
	var stdout, stderr bytes.Buffer
	run([]string{"-c", writeConfig(t, validConfig)}, env(vars), &stdout, &stderr)
}
