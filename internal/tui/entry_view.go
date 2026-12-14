package tui

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"charm.land/lipgloss/v2"

	"github.com/jstewart/jstlogger/internal/indexfmt"
	"github.com/jstewart/jstlogger/internal/qsoentry"
)

// entryView renders the New QSO screen in width by height cells: the tab
// bar, the open tab, below the QSO tab the worked-before panel, and a
// status line.
func (m Model) entryView(width, height int) string {
	st, e := m.styles, &m.entry
	lines := []string{tabBar(st, e.tabNames(), slices.Index(e.tabs(), e.tab), width)}
	form, end := m.entryBody(width)
	lines = append(lines, form[e.skip(len(form), end, height):]...)
	lines = lines[:min(len(lines), max(height-1, 0))]
	for len(lines) < height-1 {
		lines = append(lines, "")
	}
	status := "New QSO · post"
	switch {
	case e.editing:
		status = "Edit QSO"
	case e.live:
		status = "New QSO · live"
	}
	switch {
	case e.saving:
		status += " · Saving…"
	case e.err != nil:
		status = st.err.Render(truncate(status+" · "+e.err.Error(), width, "…"))
	case e.msg != "":
		status += " · " + e.msg
	}
	return strings.Join(append(lines, truncate(status, width, "…")), "\n")
}

// tabNames returns the names in the tab bar of the tabs shown.
func (e *entry) tabNames() []string {
	tabs := e.tabs()
	names := make([]string, len(tabs))
	for i, t := range tabs {
		names[i] = entryTabNames[t]
	}
	return names
}

// entryBody returns the lines of the New QSO screen below the tab bar,
// each fitted to width cells: the open tab's rows and, below the QSO tab's,
// the worked-before panel. It also returns the line after the focused row
// and its errors.
func (m Model) entryBody(width int) (lines []string, end int) {
	lines, row, rows := m.entryFields(width)
	if m.entry.tab == entryTabQSO {
		lines = append(lines, m.workedView(width)...)
	}
	return lines, row + rows
}

// skip returns the number of the n body lines scrolled off the top of a
// New QSO screen height lines high, below the tab bar and above the status
// line: as far as the wheel scrolled them, or else just far enough to show
// the focused row and its errors, which end at line end. The worked-before
// panel below the QSO tab's rows is cut first.
func (e *entry) skip(n, end, height int) int {
	room := max(height-2, 0)
	if e.wheeled {
		return min(max(e.scroll, 0), max(n-room, 0))
	}
	return max(end-room, 0)
}

// wheelEntry scrolls the New QSO screen's body step lines down, or up when
// step is negative, between its first line and its last.
func (m *Model) wheelEntry(step int) {
	e := &m.entry
	form, end := m.entryBody(m.bodyWidth())
	e.scroll = e.skip(len(form), end, m.bodyHeight()) + step
	e.wheeled = true
	e.scroll = e.skip(len(form), end, m.bodyHeight())
}

// entryFields renders the open tab's rows, each fitted to width cells and
// followed by a line with the errors of its fields, if any. It also returns
// the line of the focused field's row and the number of lines that row
// takes.
func (m Model) entryFields(width int) (lines []string, focus, rows int) {
	e := &m.entry
	lw := entryLayouts[e.tab].labelWidth
	for _, row := range e.rows(e.tab) {
		colWidth := width
		if len(row) > 1 {
			colWidth = max(width-2, 0) / 2
		}
		cells := make([]string, len(row))
		var errs []string
		for i, f := range row {
			cells[i] = m.entryCell(f, colWidth, lw)
			var msg string
			if err := e.errs[f]; err != nil {
				msg = m.styles.err.Render(truncate("✗ "+err.Error(), max(colWidth-lw-2, 0), "…"))
			}
			errs = append(errs, fit(strings.Repeat(" ", lw+2)+msg, colWidth))
		}
		start := len(lines)
		lines = append(lines, joinCells(cells, colWidth)...)
		if slices.ContainsFunc(row, func(f qsoentry.Field) bool { return e.errs[f] != nil }) {
			lines = append(lines, strings.TrimRight(strings.Join(errs, "  "), " "))
		}
		if e.list.open && slices.Contains(row, e.focus) {
			lines = append(lines, m.entryList(slices.Index(row, e.focus), width, colWidth, lw)...)
		}
		if slices.Contains(row, e.focus) {
			focus, rows = start, len(lines)-start
		}
	}
	return lines, focus, rows
}

// entryList renders the open list below the value of the field in column
// col of a row of fields colWidth cells wide, labeled lw cells wide, fitted
// to width cells. In a narrow window it takes the whole width.
func (m Model) entryList(col, width, colWidth, lw int) []string {
	indent := col*(colWidth+2) + lw + 2
	if width-indent < entryListMinWidth {
		indent = 0
	}
	lines := m.entry.list.view(m.styles, width-indent)
	for i, l := range lines {
		lines[i] = strings.Repeat(" ", indent) + l
	}
	return lines
}

// joinCells lays out cells side by side, each fitted to width cells, two
// apart. A cell such as the notes takes more than one line, and the cells
// beside it are blank below their own lines.
func joinCells(cells []string, width int) []string {
	split := make([][]string, len(cells))
	height := 1
	for i, c := range cells {
		split[i] = strings.Split(c, "\n")
		height = max(height, len(split[i]))
	}
	lines := make([]string, height)
	for l := range lines {
		parts := make([]string, len(split))
		for i, cell := range split {
			var part string
			if l < len(cell) {
				part = cell[l]
			}
			parts[i] = fit(part, width)
		}
		lines[l] = strings.TrimRight(strings.Join(parts, "  "), " ")
	}
	return lines
}

// entryCell renders field f, labeled with a label lw cells wide, in width
// cells. The call is followed by its DXCC entity and LoTW status and the
// grid by the bearing and distance to it. A multi-line field takes a line
// for each line of its text area.
func (m Model) entryCell(f qsoentry.Field, width, lw int) string {
	st, e := m.styles, &m.entry
	focused := f == e.focus
	label := st.label.Render(pad(entryLabels[f], lw))
	if focused {
		label = st.title.Render(pad(entryLabels[f], lw))
	}
	room := max(width-lw-2, 1)
	var value string
	switch {
	case isMultiLine(f):
		// The lines after the first line up under it.
		value = strings.ReplaceAll(e.area(f).View(), "\n", "\n"+strings.Repeat(" ", lw+2))
	case isPicked(f):
		// The hand mark keeps its room, cutting the description first.
		mark := m.entryHandMark(f)
		if mark != "" {
			room -= lipgloss.Width(mark) + 2
		}
		value = e.picker(f).view(st, focused, room)
		if mark != "" {
			value += "  " + mark
		}
	default:
		suffix, suffixAt := m.entrySuffix(f)
		// A copy, since the view must not resize the widget the copies of
		// the Model share.
		in := *e.input(f)
		if c := e.offCopy(f); c != "" {
			in.Placeholder = c
		}
		inWidth := room
		if suffix != "" {
			// The suffix sits next to the value rather than at the far side.
			inWidth = max(min(room-lipgloss.Width(suffix)-2, suffixAt), 1)
		}
		// The input needs a cell for the cursor past the end of its value.
		in.SetWidth(max(inWidth-1, 1))
		value = in.View()
		if e.readOnly(f) {
			value = st.muted.Render(in.Value())
		}
		if suffix != "" {
			value = pad(value, inWidth) + "  " + suffix
		}
	}
	return label + "  " + value
}

// entrySuffix returns what follows field f's value, styled, and the width
// of the input before it: the DXCC entity, LoTW status and callbook status
// after the call, the path after the grid and the hand mark after the freq
// and band. It returns "" for other fields.
func (m Model) entrySuffix(f qsoentry.Field) (string, int) {
	switch f {
	case qsoentry.Freq, qsoentry.Band:
		// A freq to the hertz in MHz, or the longest band, and the cursor.
		width := 11
		if f == qsoentry.Band {
			width = 6
		}
		if mark := m.entryHandMark(f); mark != "" {
			return mark, width
		}
	case qsoentry.Call:
		// A long portable call, such as VE3/W1ABC/P, and the cursor.
		parts := slices.DeleteFunc([]string{m.entryDXCC(), m.entryLoTW(), m.entryCallbook()}, func(s string) bool { return s == "" })
		return strings.Join(parts, "  "), 14
	case qsoentry.Gridsquare:
		// An 8-character locator and the cursor.
		if path := m.entryPath(); path != "" {
			return m.styles.muted.Render(path), 9
		}
	}
	return "", 0
}

// entryHandMark returns the mark, styled, of a rig field edited by hand
// that no longer follows the rig, or "" for any other field.
func (m Model) entryHandMark(f qsoentry.Field) string {
	e := &m.entry
	if m.rig == nil || !e.live || !slices.Contains(entryRigFields, f) || !e.hand[f] {
		return ""
	}
	return m.styles.muted.Render("manual")
}

// entryPath returns the bearing and distance from our grid, on the Station
// tab, to the grid in the form, in the index's distance unit, or "" when
// either grid is missing or invalid.
func (m Model) entryPath() string {
	myGrid := strings.TrimSpace(m.entry.value(qsoentry.MyGridsquare))
	grid := strings.TrimSpace(m.entry.value(qsoentry.Gridsquare))
	km, bearing, err := qsoentry.Path(myGrid, grid)
	if err != nil {
		return ""
	}
	unit := m.idx.unit
	if unit != indexfmt.Mi {
		unit = indexfmt.Km
	}
	// A bearing that rounds up to 360° is due north.
	return fmt.Sprintf("%d° · %s %s", int(math.Round(bearing))%360, indexfmt.FormatDistance(km, unit), unit)
}

// fit cuts the styled s to width cells, or pads it out to width.
func fit(s string, width int) string {
	if width <= 0 {
		// MaxWidth(0) is no limit.
		return ""
	}
	return pad(lipgloss.NewStyle().MaxWidth(width).Render(s), width)
}

// sizeEntryAreas fits the multi-line fields to the body width beside their
// labels, and the notes field to the Notes tab of a body height lines tall,
// below the tab bar and above the status line.
func (m *Model) sizeEntryAreas(height int) {
	for _, f := range entryMultiLine {
		lw := entryLayouts[entryTabOf(f)].labelWidth
		m.entry.area(f).SetWidth(max(m.bodyWidth()-lw-2, 1))
	}
	m.entry.area(qsoentry.Notes).SetHeight(max(height-2, 1))
}
