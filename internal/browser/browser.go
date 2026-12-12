// Package browser opens URLs in the user's web browser by handing them to
// the platform's opener command (open on macOS, xdg-open on Linux and the
// BSDs, rundll32 url.dll,FileProtocolHandler on Windows). It knows nothing
// about the terminal UI.
package browser

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"time"
)

// Open opens url in the user's browser using open on macOS, xdg-open on
// Linux and the BSDs, and rundll32 url.dll,FileProtocolHandler on Windows.
// It returns an error wrapping errors.ErrUnsupported when the platform has
// no known opener command.
func Open(ctx context.Context, url string) error {
	return openOn(ctx, runtime.GOOS, url)
}

// openOn opens url with the opener command for goos.
func openOn(ctx context.Context, goos, url string) error {
	argv, err := command(goos)
	if err != nil {
		return fmt.Errorf("open %s: %w", url, err)
	}
	return run(ctx, argv, url)
}

// command returns the command that opens a URL on goos: the program name
// followed by any fixed arguments that go before the URL.
func command(goos string) ([]string, error) {
	switch goos {
	case "darwin":
		return []string{"open"}, nil
	case "linux", "freebsd", "netbsd", "openbsd":
		return []string{"xdg-open"}, nil
	case "windows":
		// Not cmd /c start, which would treat & and similar characters in
		// the URL as shell syntax.
		return []string{"rundll32", "url.dll,FileProtocolHandler"}, nil
	default:
		return nil, fmt.Errorf("open a browser on %s: %w", goos, errors.ErrUnsupported)
	}
}

// outputDelay bounds how long run waits for the opener's output to close
// after it exits. xdg-open can start a browser that inherits its output and
// keeps it open for as long as the browser runs.
const outputDelay = time.Second

// run runs the command argv, with url appended as its last argument, and
// waits for it to exit. argv holds the program name and any fixed
// arguments. The URL is passed as a single argument, never through a
// shell. When the command fails, any output it produced is included in
// the error.
//
// A command still running when ctx is done is left running, and run
// returns nil: xdg-open with no desktop environment runs the browser in
// the foreground, so it exits only when the browser does.
func run(ctx context.Context, argv []string, url string) error {
	if len(argv) == 0 {
		return fmt.Errorf("open %s: no opener command", url)
	}
	args := append(slices.Clone(argv[1:]), url)
	cmd := exec.Command(argv[0], args...)
	cmd.WaitDelay = outputDelay
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("open %s: %w", url, err)
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	var err error
	select {
	case err = <-done:
	case <-ctx.Done():
		return nil
	}
	if err == nil || errors.Is(err, exec.ErrWaitDelay) {
		// ErrWaitDelay means the opener succeeded but something it started
		// still holds its output.
		return nil
	}
	if msg := strings.TrimSpace(out.String()); msg != "" {
		return fmt.Errorf("open %s: %w: %s", url, err, msg)
	}
	return fmt.Errorf("open %s: %w", url, err)
}
