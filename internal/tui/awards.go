package tui

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"

	"github.com/jstewart/jstlogger/internal/awards"
)

// awardsScreen is the Awards screen, shown in the body in place of the
// index while open: progress toward DXCC, overall, in each mode class and
// on each band, above the list of entities worked.
type awardsScreen struct {
	open bool
	// gen numbers the loads, so a load the screen no longer waits for,
	// as after it closed, is dropped.
	gen int
	// loaded reports whether a load has landed, with dxcc or err.
	loaded bool
	dxcc   awards.DXCC
	err    error
	// cursor is the entity under the cursor, and top the first one shown.
	cursor, top int
}

// awardsLoadedMsg carries the DXCC progress loaded for the Awards screen's
// opening gen, or the error loading it.
type awardsLoadedMsg struct {
	gen  int
	dxcc awards.DXCC
	err  error
}

// awardsKeyMap holds the Awards screen's keybindings.
type awardsKeyMap struct {
	Next     key.Binding
	Prev     key.Binding
	PageDown key.Binding
	PageUp   key.Binding
	First    key.Binding
	Last     key.Binding
	// List limits the index to the QSOs with the entity under the cursor.
	List  key.Binding
	Close key.Binding
	// Quit replaces the global quit binding, since q closes the screen.
	Quit key.Binding
	Help key.Binding
}

// defaultAwardsKeys returns the Awards screen's keybindings.
func defaultAwardsKeys() awardsKeyMap {
	return awardsKeyMap{
		Next:     key.NewBinding(key.WithKeys("j", "down"), key.WithHelp("j/↓", "next")),
		Prev:     key.NewBinding(key.WithKeys("k", "up"), key.WithHelp("k/↑", "prev")),
		PageDown: key.NewBinding(key.WithKeys("z", "pgdown", "right"), key.WithHelp("z/pgdn", "next page")),
		PageUp:   key.NewBinding(key.WithKeys("Z", "pgup", "left"), key.WithHelp("Z/pgup", "prev page")),
		First:    key.NewBinding(key.WithKeys("=", "home"), key.WithHelp("=/home", "first")),
		Last:     key.NewBinding(key.WithKeys("*", "end"), key.WithHelp("*/end", "last")),
		List:     key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "list QSOs")),
		Close:    key.NewBinding(key.WithKeys("esc", "q"), key.WithHelp("esc/q", "close")),
		Quit:     key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quit")),
		Help:     key.NewBinding(key.WithKeys("?", "f1"), key.WithHelp("?/f1", "help")),
	}
}

func (k awardsKeyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Next, k.Prev, k.List, k.Close, k.Help}
}

func (k awardsKeyMap) FullHelp() [][]key.Binding {
	return sectionKeys(k.sections())
}

func (k awardsKeyMap) sections() []helpSection {
	return []helpSection{
		{"navigation", []key.Binding{k.Next, k.Prev, k.PageDown, k.PageUp, k.First, k.Last}},
		{"awards", []key.Binding{k.List, k.Close}},
		{"general", []key.Binding{k.Help, k.Quit}},
	}
}

// openAwards opens the Awards screen and loads the DXCC progress.
func (m Model) openAwards() (Model, tea.Cmd) {
	m.awards = awardsScreen{open: true, gen: m.awards.gen + 1}
	return m, loadAwardsCmd(m.logbook, m.awards.gen)
}

// closeAwards closes the Awards screen. A load under way is dropped.
func (m Model) closeAwards() Model {
	m.awards = awardsScreen{gen: m.awards.gen + 1}
	return m
}

// reloadAwards loads the DXCC progress again, after a change to the
// logbook, keeping the cursor where it is.
func (m Model) reloadAwards() (Model, tea.Cmd) {
	m.awards.gen++
	return m, loadAwardsCmd(m.logbook, m.awards.gen)
}

// loadAwardsCmd returns a command that loads the DXCC progress of the
// QSOs in s for the Awards screen's opening gen.
func loadAwardsCmd(s awards.Slotter, gen int) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), logbookTimeout)
		defer cancel()
		d, err := awards.LoadDXCC(ctx, s)
		return awardsLoadedMsg{gen: gen, dxcc: d, err: err}
	}
}

// apply keeps the DXCC progress the screen last asked for, keeping
// the cursor on the list.
func (a *awardsScreen) apply(msg awardsLoadedMsg) {
	if !a.open || msg.gen != a.gen {
		return
	}
	a.loaded, a.dxcc, a.err = true, msg.dxcc, msg.err
	a.moveTo(a.cursor)
}

// moveTo moves the cursor to entity i, kept within the list.
func (a *awardsScreen) moveTo(i int) {
	a.cursor = max(min(i, len(a.dxcc.Entities)-1), 0)
}

// updateAwards handles a key press on the Awards screen.
func (m Model) updateAwards(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	k, a := m.awardsKeys, &m.awards
	page := max(m.awardsListHeight(), 1)
	switch {
	case key.Matches(msg, k.Close):
		return m.closeAwards(), nil
	case key.Matches(msg, k.Next):
		a.moveTo(a.cursor + 1)
	case key.Matches(msg, k.Prev):
		a.moveTo(a.cursor - 1)
	case key.Matches(msg, k.PageDown):
		a.moveTo(a.cursor + page)
	case key.Matches(msg, k.PageUp):
		a.moveTo(a.cursor - page)
	case key.Matches(msg, k.First):
		a.moveTo(0)
	case key.Matches(msg, k.Last):
		a.moveTo(len(a.dxcc.Entities) - 1)
	case key.Matches(msg, k.List):
		return m.listEntity()
	}
	a.top = a.scrolled(page)
	return m, nil
}

// scrolled returns the first entity to show in rows rows: the one shown
// first now, moved as little as keeps the cursor in view.
func (a awardsScreen) scrolled(rows int) int {
	return max(min(max(a.top, a.cursor-rows+1), a.cursor), 0)
}

// listEntity closes the Awards screen and limits the index to the QSOs
// with the entity under the cursor, with the ~D pattern, so the limit
// prompt shows how to get there again. It does nothing without an entity.
func (m Model) listEntity() (Model, tea.Cmd) {
	a := m.awards
	if a.cursor >= len(a.dxcc.Entities) {
		return m, nil
	}
	pat := "~D " + strconv.Itoa(a.dxcc.Entities[a.cursor].Code)
	m = m.closeAwards()
	cmd, err := m.limitIndex(pat)
	if err != nil {
		// The pattern is built here, so it always parses.
		m.idx.msg = err.Error()
		return m, nil
	}
	m.patterns.add(pat)
	return m, cmd
}

// awardsSummaryLines is the number of lines awardsSummary renders above
// the entity list besides one per band: the totals and a blank line, the
// table's heading and its all-bands row, and a blank line and the list's
// heading.
const awardsSummaryLines = 6

// awardsListHeight is the number of entity rows the Awards screen shows.
func (m Model) awardsListHeight() int {
	return m.bodyHeight() - awardsSummaryLines - len(m.awards.dxcc.Bands())
}

// awardsView renders the Awards screen in width by height cells: the
// summary, then as many entities as fit, scrolled to keep the cursor in
// view.
func (m Model) awardsView(width, height int) string {
	st, a := m.styles, m.awards
	if !a.loaded {
		return st.muted.Render("Loading…")
	}
	if a.err != nil {
		return st.err.Render(truncate(a.err.Error(), width, "…"))
	}
	lines := m.awardsSummary(width)
	if len(a.dxcc.Entities) == 0 {
		lines = append(lines, st.muted.Render("No QSOs with a DXCC entity yet."))
		return strings.Join(lines, "\n")
	}
	rows := max(height-len(lines), 1)
	top := a.scrolled(rows)
	for i := top; i < min(top+rows, len(a.dxcc.Entities)); i++ {
		line := pad(truncate(entityRow(a.dxcc.Entities[i]), width, "…"), width)
		if i == a.cursor {
			line = st.cursor.Render(line)
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

// awardsSummary renders the lines above the entity list: the DXCC totals,
// the worked and confirmed counts in each mode class, for all bands and on
// each band, and the list's heading.
func (m Model) awardsSummary(width int) []string {
	st, d := m.styles, m.awards.dxcc
	all := d.Count(awards.Selector{})
	lines := []string{
		truncate(st.label.Render("DXCC")+"  "+fmt.Sprintf("%d of %d worked · %d confirmed (LoTW %d · card %d)",
			all.Worked, d.Current(), all.Confirmed, all.LoTW, all.Card), width, "…"),
		"",
	}
	header := fmt.Sprintf("%-10s", "")
	for _, c := range awards.Classes {
		header += fmt.Sprintf("  %-9s", c)
	}
	lines = append(lines, st.indexHeader.Render(truncate(header+"  worked / confirmed", width, "…")))
	for _, band := range append([]string{""}, d.Bands()...) {
		name := band
		if name == "" {
			name = "All bands"
		}
		row := fmt.Sprintf("%-10s", name)
		for _, c := range awards.Classes {
			n := d.Count(awards.Selector{Band: band, Class: c})
			row += fmt.Sprintf("  %-9s", fmt.Sprintf("%d / %d", n.Worked, n.Confirmed))
		}
		lines = append(lines, truncate(strings.TrimRight(row, " "), width, "…"))
	}
	return append(lines, "", st.indexHeader.Render(truncate(
		fmt.Sprintf("%4s  %-40s  %-9s  %-8s  %s", "Code", "Entity", "Confirmed", "Bands", "QSOs"), width, "…")))
}

// entityRow renders an entity in the Awards screen's list: its code, name,
// how it is confirmed, and the number of bands and QSOs.
func entityRow(e awards.Entity) string {
	name := e.Name
	if e.Deleted {
		name += " (deleted)"
	}
	var conf []string
	if e.Mixed.LoTW {
		conf = append(conf, "LoTW")
	}
	if e.Mixed.Card {
		conf = append(conf, "card")
	}
	if len(conf) == 0 {
		conf = append(conf, "worked")
	}
	return fmt.Sprintf("%4d  %-40s  %-9s  %-8s  %s",
		e.Code, name, strings.Join(conf, " "), plural(len(e.Bands), "band"), plural(e.Mixed.QSOs, "QSO"))
}
