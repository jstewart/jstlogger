package tui

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/logbook"
)

var awardsKey = keyPress('D', 0)

// awardsQSOs are the fixture QSOs of the awards tests: the US on 20m SSB
// confirmed through LoTW and on 40m CW; England on 20m FT8, confirmed by
// card; Canada on 20m FT8; Abu Ail, deleted, on 20m CW, confirmed by
// card; and a QSO with no entity.
var awardsQSOs = func() []logbook.QSO {
	entity := func(code int) sql.Null[int] { return sql.Null[int]{V: code, Valid: true} }
	rcvd := func(service string) []logbook.Confirmation {
		return []logbook.Confirmation{{Service: service, Rcvd: "Y"}}
	}
	return []logbook.QSO{
		{StartUTC: entryDaysAgo(50), Call: "W1AW", Band: "20m", Mode: "SSB", DXCC: entity(291), Confirmations: rcvd(logbook.ServiceLoTW)},
		{StartUTC: entryDaysAgo(40), Call: "K1ABC", Band: "40m", Mode: "CW", DXCC: entity(291)},
		{StartUTC: entryDaysAgo(30), Call: "G4ABC", Band: "20m", Mode: "MFSK", Submode: "FT8", DXCC: entity(223), Confirmations: rcvd(logbook.ServiceCard)},
		{StartUTC: entryDaysAgo(20), Call: "VE3XYZ", Band: "20m", Mode: "MFSK", Submode: "FT8", DXCC: entity(1)},
		{StartUTC: entryDaysAgo(10), Call: "4W1A", Band: "20m", Mode: "CW", DXCC: entity(2), Confirmations: rcvd(logbook.ServiceCard)},
		{StartUTC: entryDaysAgo(5), Call: "W1AW/MM", Band: "20m", Mode: "SSB"},
	}
}()

// newAwardsModel returns a model over a logbook of qsos, in a window big
// enough for the awards screen, with the index loaded.
func newAwardsModel(t *testing.T, s logbook.Store) Model {
	t.Helper()
	m := New(WithLogbook(s))
	m = runIndex(t, m, m.Init())
	m, cmd := update(t, m, tea.WindowSizeMsg{Width: 100, Height: 40})
	return runIndex(t, m, cmd)
}

func TestAwardsScreen(t *testing.T) {
	m := newAwardsModel(t, newWorkedStore(t, awardsQSOs...))
	m = press(t, m, awardsKey)
	require.True(t, m.awards.open)

	body := bodyText(m)
	// Abu Ail is deleted, so it's listed but not counted.
	assert.Contains(t, body, "DXCC  3 of 340 worked · 2 confirmed (LoTW 1 · card 1)")
	assert.Regexp(t, `All bands\s+3 / 2\s+1 / 1\s+1 / 0\s+2 / 1`, body)
	assert.Regexp(t, `40m\s+1 / 0\s+0 / 0\s+1 / 0\s+0 / 0`, body)
	assert.Regexp(t, `20m\s+3 / 2\s+1 / 1\s+0 / 0\s+2 / 1`, body)
	assert.Less(t, strings.Index(body, "40m "), strings.Index(body, "20m "), "bands go by frequency")

	assert.Regexp(t, `2\s+ABU AIL IS\. \(deleted\)\s+card\s+1 band\s+1 QSO`, body)
	assert.Regexp(t, `1\s+CANADA\s+worked\s+1 band\s+1 QSO`, body)
	assert.Regexp(t, `223\s+ENGLAND\s+card\s+1 band\s+1 QSO`, body)
	assert.Regexp(t, `291\s+UNITED STATES OF AMERICA\s+LoTW\s+2 bands\s+2 QSOs`, body)
	assert.Less(t, strings.Index(body, "ABU AIL"), strings.Index(body, "CANADA"), "entities go by name")
}

func TestAwardsListsTheQSOsOfAnEntity(t *testing.T) {
	m := newAwardsModel(t, newWorkedStore(t, awardsQSOs...))
	m = press(t, m, awardsKey, keyPress('j', 0), keyPress('j', 0), keyPress('j', 0), keyPress('k', 0))
	require.Equal(t, 2, m.awards.cursor)

	m = press(t, m, enterKey)
	assert.False(t, m.awards.open)
	assert.Equal(t, "~D 223", m.idx.limit.text)
	assert.Equal(t, 1, m.idx.total)
	q, ok := m.idx.current()
	require.True(t, ok)
	assert.Equal(t, "G4ABC", q.Call)
}

func TestAwardsCursorStaysOnTheList(t *testing.T) {
	m := newAwardsModel(t, newWorkedStore(t, awardsQSOs...))
	m = press(t, m, awardsKey, keyPress('k', 0))
	assert.Equal(t, 0, m.awards.cursor)
	m = press(t, m, special(tea.KeyEnd))
	assert.Equal(t, 3, m.awards.cursor)
	m = press(t, m, keyPress('j', 0))
	assert.Equal(t, 3, m.awards.cursor)
	m = press(t, m, special(tea.KeyHome))
	assert.Equal(t, 0, m.awards.cursor)
}

func TestAwardsScrollsInASmallWindow(t *testing.T) {
	m := newAwardsModel(t, newWorkedStore(t, awardsQSOs...))
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 100, Height: 13})
	m = press(t, m, awardsKey, special(tea.KeyEnd))
	body := bodyText(m)
	assert.Contains(t, body, "UNITED STATES OF AMERICA", "the cursor's row is in view")
	assert.NotContains(t, body, "ABU AIL")
}

func TestAwardsCloses(t *testing.T) {
	for name, k := range map[string]tea.KeyPressMsg{"esc": escKey, "q": keyPress('q', 0)} {
		t.Run(name, func(t *testing.T) {
			m := newAwardsModel(t, newWorkedStore(t, awardsQSOs...))
			m = press(t, m, awardsKey)
			m, cmd := update(t, m, k)
			assert.False(t, m.awards.open)
			for _, msg := range collectMsgs(cmd) {
				assert.NotEqual(t, tea.QuitMsg{}, msg, "q closes the screen rather than quitting")
			}
			assert.NotContains(t, bodyText(m), "DXCC")
		})
	}
}

func TestAwardsReloadsWhenTheLogbookChanges(t *testing.T) {
	s := newWorkedStore(t, awardsQSOs...)
	m := newAwardsModel(t, s)
	m = press(t, m, awardsKey)
	_, err := s.Add(t.Context(), logbook.QSO{StartUTC: entryDaysAgo(1), Call: "JA1ABC", Band: "20m", Mode: "CW",
		DXCC: sql.Null[int]{V: 339, Valid: true}})
	require.NoError(t, err)

	m, cmd := update(t, m, LogbookChanged{})
	m = runIndex(t, m, cmd)
	assert.Contains(t, bodyText(m), "DXCC  4 of 340 worked")
}

func TestAwardsEmpty(t *testing.T) {
	m := newAwardsModel(t, newWorkedStore(t))
	m = press(t, m, awardsKey)
	body := bodyText(m)
	assert.Contains(t, body, "DXCC  0 of 340 worked")
	assert.Contains(t, body, "No QSOs with a DXCC entity yet.")
	m = press(t, m, enterKey)
	assert.True(t, m.awards.open, "enter does nothing without an entity")
}

// failingSlotsStore is a logbook whose Slots fails.
type failingSlotsStore struct {
	logbook.Store
}

func (failingSlotsStore) Slots(context.Context, logbook.Expr) ([]logbook.Slot, error) {
	return nil, errors.New("disk on fire")
}

func TestAwardsLoadFails(t *testing.T) {
	m := newAwardsModel(t, failingSlotsStore{newWorkedStore(t, awardsQSOs...)})
	m = press(t, m, awardsKey)
	assert.Contains(t, bodyText(m), "disk on fire")
}

func TestAwardsLoading(t *testing.T) {
	m := newAwardsModel(t, newWorkedStore(t, awardsQSOs...))
	m, _ = update(t, m, awardsKey)
	assert.Contains(t, bodyText(m), "Loading…")
}

func TestAwardsDropsStaleLoads(t *testing.T) {
	m := newAwardsModel(t, newWorkedStore(t, awardsQSOs...))
	m = press(t, m, awardsKey)
	m, _ = update(t, m, awardsLoadedMsg{gen: m.awards.gen - 1, err: errors.New("stale")})
	assert.NotContains(t, bodyText(m), "stale")
}

func TestAwardsKeyNeedsALogbook(t *testing.T) {
	m := New()
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 100, Height: 40})
	m, _ = update(t, m, awardsKey)
	assert.False(t, m.awards.open)
}

func TestAwardsPages(t *testing.T) {
	m := newAwardsModel(t, newWorkedStore(t, awardsQSOs...))
	m, _ = update(t, m, tea.WindowSizeMsg{Width: 100, Height: 13})
	m = press(t, m, awardsKey, special(tea.KeyPgDown))
	assert.Equal(t, 3, m.awards.cursor, "a page is the 3 rows shown")
	m = press(t, m, special(tea.KeyPgUp))
	assert.Equal(t, 0, m.awards.cursor)
}

func TestAwardsWheel(t *testing.T) {
	m := newAwardsModel(t, newWorkedStore(t, awardsQSOs...))
	m = press(t, m, awardsKey)
	m, _ = update(t, m, wheelDown())
	assert.Positive(t, m.awards.cursor)
	m, _ = update(t, m, wheelUp())
	assert.Zero(t, m.awards.cursor)
}

func TestAwardsHelp(t *testing.T) {
	m := newAwardsModel(t, newWorkedStore(t, awardsQSOs...))
	m = press(t, m, awardsKey)
	assert.Contains(t, bodyText(m), "enter list QSOs", "the footer shows the screen's keys")
	m = press(t, m, f1Key)
	require.True(t, m.helpModal.open)
	body := bodyText(m)
	assert.Contains(t, body, "list QSOs")
	assert.Contains(t, body, "ctrl+c")
}

func TestAwardsKeyInIndexHelp(t *testing.T) {
	m := newAwardsModel(t, newWorkedStore(t, awardsQSOs...))
	var descs []string
	for _, sec := range m.indexKeys.sections() {
		for _, b := range sec.keys {
			if b.Enabled() {
				descs = append(descs, b.Help().Desc)
			}
		}
	}
	assert.Contains(t, descs, "DXCC awards")
}
