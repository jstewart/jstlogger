package main

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"path/filepath"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/config"
	"github.com/jstewart/jstlogger/internal/logbook"
	"github.com/jstewart/jstlogger/internal/tui"
)

func TestWatchLogbookTellsTheUI(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	session := config.Session{Config: config.Config{Logbook: config.Logbook{Path: path}}}
	store, err := openLogbook(t.Context(), session, io.Discard)
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, store.Close()) })
	other, err := logbook.OpenExisting(t.Context(), path, logbook.Options{})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, other.Close()) })

	ctx, cancel := context.WithCancel(t.Context())
	sent := make(chan tea.Msg, 10)
	done := make(chan struct{})
	go func() {
		defer close(done)
		watchLogbook(ctx, store, time.Millisecond, slog.New(slog.DiscardHandler), func(m tea.Msg) { sent <- m })
	}()

	_, err = other.Add(t.Context(), logbook.QSO{StartUTC: time.Date(2026, 1, 2, 3, 4, 0, 0, time.UTC), Call: "W1AW"})
	require.NoError(t, err)
	select {
	case msg := <-sent:
		assert.Equal(t, tui.LogbookChanged{}, msg)
	case <-time.After(time.Second):
		t.Fatal("the UI wasn't told")
	}
	cancel()
	<-done
}

func TestWatchLogbookLogsError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logbook.db")
	session := config.Session{Config: config.Config{Logbook: config.Logbook{Path: path}}}
	store, err := openLogbook(t.Context(), session, io.Discard)
	require.NoError(t, err)
	require.NoError(t, store.Close())
	var logs bytes.Buffer

	watchLogbook(t.Context(), store, time.Millisecond, slog.New(slog.NewTextHandler(&logs, nil)), func(tea.Msg) {})

	assert.Contains(t, logs.String(), "watching the logbook for other programs' changes")
}
