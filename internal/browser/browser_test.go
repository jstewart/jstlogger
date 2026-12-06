package browser

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// helperEnv names the variable that makes the test binary act as a fake
// opener command instead of running the tests.
const helperEnv = "JSTLOGGER_BROWSER_TEST_HELPER"

// sleepFor is how long a fake opener, or the browser it starts, keeps
// running. It is well past outputDelay and the tests' contexts.
const sleepFor = 5 * time.Second

func TestMain(m *testing.M) {
	switch os.Getenv(helperEnv) {
	case "fail":
		fmt.Fprintf(os.Stderr, "cannot open %s\n", os.Args[len(os.Args)-1])
		os.Exit(3)
	case "succeed":
		os.Exit(0)
	case "background":
		// Start a "browser" that inherits this opener's output, then exit.
		browser := exec.Command(os.Args[0])
		browser.Env = append(os.Environ(), helperEnv+"=sleep")
		browser.Stdout = os.Stdout
		browser.Stderr = os.Stderr
		if err := browser.Start(); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	case "sleep":
		time.Sleep(sleepFor)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// fakeOpener returns the path of a fake opener command that behaves as
// mode says: "fail", "succeed", "background" or "sleep". It is the test
// binary itself, so it runs on every platform.
func fakeOpener(t *testing.T, mode string) string {
	t.Helper()
	t.Setenv(helperEnv, mode)
	return os.Args[0]
}

func TestCommand(t *testing.T) {
	tests := []struct {
		goos        string
		want        string
		unsupported bool
	}{
		{goos: "darwin", want: "open"},
		{goos: "linux", want: "xdg-open"},
		{goos: "freebsd", want: "xdg-open"},
		{goos: "netbsd", want: "xdg-open"},
		{goos: "openbsd", want: "xdg-open"},
		{goos: "windows", unsupported: true},
		{goos: "plan9", unsupported: true},
		{goos: "", unsupported: true},
	}
	for _, tt := range tests {
		t.Run(tt.goos, func(t *testing.T) {
			got, err := command(tt.goos)
			if tt.unsupported {
				require.Error(t, err)
				assert.ErrorIs(t, err, errors.ErrUnsupported)
				assert.Empty(t, got)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestOpenOnUnsupportedGOOS(t *testing.T) {
	err := openOn(context.Background(), "windows", "https://example.com")
	require.Error(t, err)
	assert.ErrorIs(t, err, errors.ErrUnsupported)
	assert.Contains(t, err.Error(), "https://example.com")
}

func TestRunMissingCommand(t *testing.T) {
	name := filepath.Join(t.TempDir(), "no-such-browser")
	err := run(context.Background(), name, "https://example.com")
	require.Error(t, err)
	assert.Contains(t, err.Error(), "open https://example.com")
	var execErr *exec.Error
	var pathErr *os.PathError
	assert.True(t, errors.As(err, &execErr) || errors.As(err, &pathErr),
		"want an exec or path error, got %T: %v", err, err)
}

func TestRunFailingCommandIncludesOutput(t *testing.T) {
	opener := fakeOpener(t, "fail")

	err := run(context.Background(), opener, "https://example.com")
	require.Error(t, err)
	var exitErr *exec.ExitError
	require.ErrorAs(t, err, &exitErr)
	assert.Equal(t, 3, exitErr.ExitCode())
	assert.Contains(t, err.Error(), "open https://example.com")
	assert.Contains(t, err.Error(), "cannot open https://example.com")
}

func TestRunSucceeds(t *testing.T) {
	opener := fakeOpener(t, "succeed")

	assert.NoError(t, run(context.Background(), opener, "https://example.com"))
}

// TestRunDoesNotWaitForBrowser covers an opener such as xdg-open that
// exits after starting a browser which keeps the opener's output open.
func TestRunDoesNotWaitForBrowser(t *testing.T) {
	opener := fakeOpener(t, "background")

	start := time.Now()
	assert.NoError(t, run(context.Background(), opener, "https://example.com"))
	assert.Less(t, time.Since(start), sleepFor)
}

// TestRunForegroundBrowser covers an opener such as xdg-open with no
// desktop environment, which runs the browser in the foreground and so
// outlives ctx.
func TestRunForegroundBrowser(t *testing.T) {
	opener := fakeOpener(t, "sleep")

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	start := time.Now()
	assert.NoError(t, run(ctx, opener, "https://example.com"))
	assert.Less(t, time.Since(start), sleepFor)
}
