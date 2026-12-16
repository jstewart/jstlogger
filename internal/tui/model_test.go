package tui

import (
	"context"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/logbook"
)

func keyPress(code rune, mod tea.KeyMod) tea.KeyPressMsg {
	k := tea.KeyPressMsg{Code: code, Mod: mod}
	if mod == 0 {
		k.Text = string(code)
	}
	return k
}

// update runs msg through m and returns the resulting Model.
func update(t *testing.T, m Model, msg tea.Msg) (Model, tea.Cmd) {
	t.Helper()
	next, cmd := m.Update(msg)
	got, ok := next.(Model)
	require.True(t, ok, "Update returned %T, want tui.Model", next)
	return got, cmd
}

func TestInit(t *testing.T) {
	assert.Nil(t, New(t.Context(), WithBackground(true)).Init(), "nothing to load or ask for")
}

func TestQuitKeys(t *testing.T) {
	tests := []struct {
		name string
		msg  tea.KeyPressMsg
	}{
		{"q", keyPress('q', 0)},
		{"ctrl+c", keyPress('c', tea.ModCtrl)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, cmd := update(t, New(t.Context()), tt.msg)
			require.NotNil(t, cmd)
			assert.IsType(t, tea.QuitMsg{}, cmd())
		})
	}
}

func TestOtherKeysDoNotQuit(t *testing.T) {
	_, cmd := update(t, New(t.Context()), keyPress('x', 0))
	assert.Nil(t, cmd)
}

func TestHelpToggle(t *testing.T) {
	m := New(t.Context())
	require.False(t, m.helpModal.open)

	m, _ = update(t, m, keyPress('?', 0))
	assert.True(t, m.helpModal.open, "first ? should open help")

	m, _ = update(t, m, keyPress('?', 0))
	assert.False(t, m.helpModal.open, "second ? should close help")
}

func TestWindowSize(t *testing.T) {
	tests := []struct {
		name          string
		width, height int
		showAll       bool
	}{
		{"short help", 80, 24, false},
		{"help open", 80, 24, true},
		{"small terminal", 40, 10, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := New(t.Context())
			if tt.showAll {
				m = m.openHelp()
			}
			m, _ = update(t, m, tea.WindowSizeMsg{Width: tt.width, Height: tt.height})

			assert.Equal(t, tt.width, m.width)
			assert.Equal(t, tt.height, m.height)

			v := m.View()
			assert.True(t, v.AltScreen)
			assert.Equal(t, tt.height, lipgloss.Height(v.Content), "view should fill the terminal height")
			assert.LessOrEqual(t, lipgloss.Width(v.Content), tt.width, "view should not exceed the terminal width")
		})
	}
}

func TestViewShowsEmptyState(t *testing.T) {
	m, _ := update(t, New(t.Context()), tea.WindowSizeMsg{Width: 80, Height: 24})
	assert.Contains(t, m.View().Content, "No QSOs yet.")
}

// blockingLogbook is a logbook.Store whose Count blocks until its context
// is done.
type blockingLogbook struct {
	logbook.Store
}

func (blockingLogbook) Count(ctx context.Context, _ logbook.Expr) (int, error) {
	<-ctx.Done()
	return 0, ctx.Err()
}

func TestCancellingTheProgramContextCancelsPendingCommands(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	m := New(ctx, WithBackground(true), WithLogbook(blockingLogbook{}))
	cmd := m.Init()
	require.NotNil(t, cmd)

	done := make(chan tea.Msg, 1)
	go func() { done <- cmd() }()
	cancel()

	select {
	case msg := <-done:
		got, ok := msg.(indexLoadedMsg)
		require.True(t, ok, "got %T, want indexLoadedMsg", msg)
		assert.ErrorIs(t, got.err, context.Canceled)
	case <-time.After(5 * time.Second):
		require.Fail(t, "the index load was not cancelled with the program context")
	}
}
