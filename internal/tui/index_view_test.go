package tui

import (
	"database/sql"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"charm.land/lipgloss/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/indexfmt"
	"github.com/jstewart/jstlogger/internal/logbook"
)

// sgr matches the ANSI styling sequences lipgloss emits.
var sgr = regexp.MustCompile("\x1b\\[[0-9;]*m")

// osc8 matches the OSC 8 hyperlink sequences lipgloss emits, ended by BEL
// or ST.
var osc8 = regexp.MustCompile("\x1b]8;[^;]*;[^\x07\x1b]*(?:\x07|\x1b\\\\)")

// plain strips styling and hyperlinks from s.
func plain(s string) string {
	return osc8.ReplaceAllString(sgr.ReplaceAllString(s, ""), "")
}

// barBg is the SGR parameter for the dark cursor bar's background, ANSI 8.
const barBg = "100"

// offStyle returns the text of line that is not styled with the SGR
// parameter param, such as barBg, so an unbroken bar leaves none.
func offStyle(line, param string) string {
	var b strings.Builder
	on := false
	for line != "" {
		if loc := sgr.FindStringIndex(line); loc != nil && loc[0] == 0 {
			on = slices.Contains(strings.Split(line[2:loc[1]-1], ";"), param)
			line = line[loc[1]:]
			continue
		}
		r, n := utf8.DecodeRuneInString(line)
		if !on {
			b.WriteRune(r)
		}
		line = line[n:]
	}
	return b.String()
}

func TestFillBar(t *testing.T) {
	bar := defaultStyles(true).cursor
	cell := onBar(bar, lipgloss.NewStyle().Foreground(good)).Render("L")
	tests := []struct {
		name, line, want string
	}{
		{"plain", "  W1AW  ", bar.Render("  W1AW  ")},
		{"a styled cell", "1 " + cell + " W1AW  ", bar.Render("1 ") + cell + bar.Render(" W1AW  ")},
		{"styled cells side by side", cell + cell, cell + cell},
		{"an unclosed style", "1 \x1b[32mL", bar.Render("1 ") + "\x1b[32mL"},
		{"empty", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, fillBar(bar, tt.line))
		})
	}
}

func TestIndexViewPlaceholderCursor(t *testing.T) {
	x := newIndex()
	x.applyLoad(indexLoadedMsg{total: 1000, rows: testQSOs(indexBlockSize)})
	x.setHeight(5)
	x.last()

	for _, numbered := range []bool{false, true} {
		lines := strings.Split(x.view(defaultStyles(true), 78, 8, numbered), "\n")
		row := lines[len(lines)-2]
		assert.Contains(t, plain(row), "  …")
		assert.Empty(t, offStyle(row, barBg), "the placeholder under the cursor is on the bar")
		assert.Equal(t, 78, lipgloss.Width(row))
	}
}

func TestIndexCells(t *testing.T) {
	q := logbook.QSO{
		ID:              7,
		StartUTC:        time.Date(2026, 10, 31, 13, 34, 56, 0, time.FixedZone("EST", -5*3600)),
		Call:            "JA1ABC",
		Mode:            "MFSK",
		Submode:         "FT4",
		RSTSent:         "-10",
		RSTRcvd:         "+02",
		Band:            "20m",
		Country:         "Japan",
		StationCallsign: "W1AW",
	}
	x := newIndex()

	assert.Equal(t,
		[]string{" ", " ", "2026-10-31", " ", "18:34", " ", "JA1ABC", " ", "FT4", " ", "-10", " ", "+02", " ", "20m", " ", "Japan", " ", "W1AW"},
		x.format.Values(q, indexfmt.Row{}, x.unit), "UTC date and time without seconds, submode over mode")

	q.Submode = ""
	cells := x.format.Values(q, indexfmt.Row{Marked: true}, x.unit)
	assert.Equal(t, "*", cells[0])
	assert.Equal(t, "MFSK", cells[8], "mode when there is no submode")
}

// defaultCells interleaves the default format's single-space separators
// with cells, one per column.
func defaultCells(cells ...string) []string {
	out := make([]string, 0, 2*len(cells)-1)
	for i, c := range cells {
		if i > 0 {
			out = append(out, " ")
		}
		out = append(out, c)
	}
	return out
}

func TestFormatCells(t *testing.T) {
	f := newIndex().format
	cells := defaultCells("*", "2026-10-31", "13:34", "JA1ABC", "FT4", "-10", "+02", "20m", "Japan", "W1AW")

	line := formatLine(f, cells, 78)
	assert.Equal(t, 78, lipgloss.Width(line), "the line fills the width")
	assert.Equal(t, "* 2026-10-31 13:34 JA1ABC     FT4    -10   +02   20m   Japan        W1AW      ", line)

	wide := formatLine(f, cells, 100)
	assert.Equal(t, 100, lipgloss.Width(wide))
	assert.Contains(t, wide, "Japan"+strings.Repeat(" ", 30)+"W1AW", "the country takes the extra width")

	narrow := formatLine(f, cells, 30)
	assert.Equal(t, "* 2026-10-31 13:34 JA1ABC     ", narrow, "a narrow window truncates the line")

	assert.Equal(t,
		"  Date       Time  Call       Mode   RST S RST R Band  Country      Station   ",
		formatLine(f, f.Titles(), 78), "the default header")
}

func TestFormatCellsTruncatesValues(t *testing.T) {
	f := newIndex().format
	cells := defaultCells(" ", "2026-10-31", "13:34", "VP2E/W1AW/P", "FT8", "", "", "20m", "Bosnia-Herzegovina", "W1AW/VE3XYZ")

	line := formatLine(f, cells, 78)

	assert.Equal(t, 78, lipgloss.Width(line))
	assert.Contains(t, line, "VP2E/W1AW…")
	assert.Contains(t, line, "Bosnia-Herz…")
	assert.True(t, strings.HasSuffix(line, "W1AW/VE3X…"))
}

func TestFormatLineCustom(t *testing.T) {
	tests := []struct {
		name   string
		format string
		cells  []string
		width  int
		want   string
	}{
		{
			name:   "literal separators and a right-aligned column",
			format: "%-8c|%5b",
			cells:  []string{"JA1ABC", "|", "20m"},
			width:  20,
			want:   "JA1ABC  |  20m      ",
		},
		{
			name:   "right-aligned values are truncated too",
			format: "%3c|",
			cells:  []string{"JA1ABC", "|"},
			width:  6,
			want:   "JA…|  ",
		},
		{
			name:   "a natural-width column takes its value's width",
			format: "%c/%-3b",
			cells:  []string{"VP2E/W1AW", "/", "2m"},
			width:  16,
			want:   "VP2E/W1AW/2m    ",
		},
		{
			name:   "a right-aligned flexible column",
			format: "%3b %*C",
			cells:  []string{"20m", " ", "Japan"},
			width:  16,
			want:   "20m        Japan",
		},
		{
			name:   "the flexible column keeps its minimum width",
			format: "%-10c %-*C",
			cells:  []string{"JA1ABC", " ", "Bosnia-Herzegovina"},
			width:  15,
			want:   "JA1ABC     Bosn",
		},
		{
			name:   "with no flexible column the line is padded",
			format: "%-6c %4b",
			cells:  []string{"W1AW", " ", "20m"},
			width:  15,
			want:   "W1AW    20m    ",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, err := indexfmt.Parse(tt.format)
			require.NoError(t, err)
			assert.Equal(t, tt.want, formatLine(f, tt.cells, tt.width))
		})
	}
}

func TestIndexViewCustomFormat(t *testing.T) {
	f, err := indexfmt.Parse("%-8c|%5b %D")
	require.NoError(t, err)
	q := logbook.QSO{ID: 1, Call: "JA1ABC", Band: "20m", DistanceKm: sql.Null[float64]{V: 10_000, Valid: true}}

	for _, tt := range []struct {
		unit indexfmt.Unit
		row  string
	}{
		{indexfmt.Km, "JA1ABC  |  20m 10000"},
		{indexfmt.Mi, "JA1ABC  |  20m 6214"},
	} {
		t.Run(string(tt.unit), func(t *testing.T) {
			m := New(t.Context(), WithIndexFormat(f, tt.unit))
			x := m.idx
			x.applyLoad(indexLoadedMsg{total: 1, rows: []logbook.QSO{q}})
			x.setHeight(1)

			lines := strings.Split(x.view(defaultStyles(true), 30, 4, false), "\n")

			require.Len(t, lines, 4)
			assert.Equal(t, "Call    | Band Dist"+strings.Repeat(" ", 11), plain(lines[0]), "the header titles follow the format")
			assert.Equal(t, tt.row+strings.Repeat(" ", 30-len(tt.row)), plain(lines[2]))
		})
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		s     string
		width int
		tail  string
		want  string
	}{
		{"short", 10, "…", "short"},
		{"exactly", 7, "…", "exactly"},
		{"truncated", 6, "…", "trunc…"},
		{"truncated", 6, "", "trunca"},
		{"Curaçao", 5, "…", "Cura…"},
		{"日本国", 5, "…", "日本…"},
		{"abc", 0, "…", ""},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, truncate(tt.s, tt.width, tt.tail), "truncate(%q, %d, %q)", tt.s, tt.width, tt.tail)
	}
}

func TestFormatCount(t *testing.T) {
	tests := map[int]string{
		0:         "0",
		12:        "12",
		999:       "999",
		1000:      "1,000",
		4567:      "4,567",
		123456:    "123,456",
		1_234_567: "1,234,567",
		-4567:     "-4,567",
	}
	for n, want := range tests {
		assert.Equal(t, want, formatCount(n))
	}
}

func TestIndexView(t *testing.T) {
	x := loadedIndex(4_567, 5)
	x.cursor, x.top = 11, 8
	x.marks[x.blocks[0][9].ID] = true
	x.marks[x.blocks[0][11].ID] = true
	x.marks[42] = true

	lines := strings.Split(x.view(defaultStyles(true), 78, 8, false), "\n")

	require.Len(t, lines, 8, "header, rule, five rows and the status line")
	assert.True(t, strings.HasPrefix(plain(lines[0]), "  Date       Time  Call       Mode   RST S RST R Band  Country      Station"))
	assert.Equal(t, defaultStyles(true).muted.Render(strings.Repeat("─", 78)), lines[1], "a muted rule spans the width under the header")
	assert.Contains(t, lines[2], "K4559A", "row 9 is the first visible")
	assert.True(t, strings.HasPrefix(plain(lines[3]), "* "), "row 10 is marked")
	assert.True(t, strings.HasPrefix(lines[3], defaultStyles(true).indexMark.Render("*")), "the mark is colored")
	assert.True(t, strings.HasPrefix(plain(lines[5]), "* "), "the cursor row can be marked too")
	assert.Contains(t, lines[5], "K4556A")
	assert.Empty(t, offStyle(lines[5], barBg), "the cursor bar spans the row")
	assert.Equal(t, 78, lipgloss.Width(lines[5]))
	assert.Equal(t, " QSO 12/4,567  · 3 marked", plain(lines[7]))
}

func TestIndexViewNumbered(t *testing.T) {
	x := loadedIndex(4_567, 5)
	x.cursor, x.top = 11, 8
	x.marks[x.blocks[0][9].ID] = true

	lines := strings.Split(x.view(defaultStyles(true), 78, 8, true), "\n")

	require.Len(t, lines, 8, "header, rule, five rows and the status line")
	header := plain(lines[0])
	assert.True(t, strings.HasPrefix(header, "   #   Date       Time  Call"), "the number column is as wide as 4,567")
	assert.Equal(t, strings.Repeat("─", 78), plain(lines[1]), "the rule spans the number column too")
	assert.True(t, strings.HasPrefix(lines[2], "   9   "), "row 8 is QSO 9")
	assert.True(t, strings.HasPrefix(plain(lines[3]), "  10 * "), "the mark follows the number")
	assert.True(t, strings.HasPrefix(plain(lines[5]), "  12 "), "the cursor row is numbered too")
	assert.Empty(t, offStyle(lines[5], barBg), "the bar spans the number column too")
	for _, l := range lines[:7] {
		assert.Equal(t, 78, lipgloss.Width(l), "each line spans the width")
	}
	assert.Equal(t, strings.Index(header, "Call"), strings.Index(plain(lines[2]), "K4559A"), "the columns line up")
	assert.Equal(t, " QSO 12/4,567  · 1 marked", plain(lines[7]))

	unnumbered := strings.Split(x.view(defaultStyles(true), 78, 8, false), "\n")
	assert.True(t, strings.HasPrefix(plain(unnumbered[0]), "  Date"), "no number column when not numbered")
}

func TestIndexViewNumberedPlaceholder(t *testing.T) {
	x := loadedIndex(1000, 5)
	delete(x.blocks, 1)
	x.last()

	lines := strings.Split(x.view(defaultStyles(true), 40, 8, true), "\n")

	require.Len(t, lines, 8)
	for i, want := range []string{" 996   …", " 997   …", " 998   …", " 999   …", "1000   …"} {
		assert.Equal(t, want, strings.TrimRight(plain(lines[i+2]), " "))
		assert.Equal(t, 40, lipgloss.Width(lines[i+2]))
	}
}

func TestIndexViewStatusMessage(t *testing.T) {
	x := loadedIndex(3, 5)
	x.msg = msgFirstQSO

	lines := strings.Split(x.view(defaultStyles(true), 78, 8, false), "\n")

	require.Len(t, lines, 8, "the status line stays at the bottom")
	assert.Equal(t, " QSO 1/3  · You are on the first QSO.", plain(lines[7]))
}

func TestIndexViewPlaceholder(t *testing.T) {
	x := loadedIndex(1000, 5)
	delete(x.blocks, 1)
	x.last()

	lines := strings.Split(x.view(defaultStyles(true), 40, 8, false), "\n")

	require.Len(t, lines, 8)
	for _, l := range lines[2:7] {
		assert.Equal(t, "  …", strings.TrimRight(plain(l), " "))
	}
}

func TestIndexViewStates(t *testing.T) {
	st := defaultStyles(true)

	assert.Equal(t, "Loading…", plain(newIndex().view(st, 78, 10, false)))
	assert.Equal(t, "No QSOs yet.", plain(loadedIndex(0, 8).view(st, 78, 10, false)))

	limited := loadedIndex(0, 8)
	limited.limit = indexLimit{expr: logbook.All{}, text: "~b 20m"}
	assert.Equal(t, "No QSOs match the limit ~b 20m.", plain(limited.view(st, 78, 10, false)))

	x := newIndex()
	x.applyLoad(indexLoadedMsg{err: assert.AnError})
	assert.Equal(t, assert.AnError.Error(), plain(x.view(st, 78, 10, false)))
}

func TestIndexStatusSort(t *testing.T) {
	st := defaultStyles(true)
	x := loadedIndex(1234, 8)
	assert.Equal(t, " QSO 1/1,234 ", plain(x.statusView(st, 80)), "the default sort is not shown")

	x.sort = logbook.Sort{Field: logbook.SortDate}
	assert.Equal(t, " QSO 1/1,234  · sort: date", plain(x.statusView(st, 80)))

	x.sort = logbook.Sort{Field: logbook.SortCountry, Reverse: true}
	x.limit = indexLimit{expr: logbook.All{}, text: "~b 20m"}
	x.marks[1] = true

	assert.Equal(t, " QSO 1/1,234  · sort: reverse-country · limit: ~b 20m · 1 marked", plain(x.statusView(st, 80)))
}

func TestIndexStatusLimit(t *testing.T) {
	st := defaultStyles(true)
	x := loadedIndex(1234, 8)
	x.marks[1] = true
	x.msg = "No QSOs match the pattern."

	x.limit = indexLimit{expr: logbook.All{}, text: "~b 20m"}
	assert.Equal(t, " QSO 1/1,234  · limit: ~b 20m · 1 marked · No QSOs match the pattern.", plain(x.statusView(st, 80)))

	// A long limit is shortened so the marks and message still fit.
	x.limit.text = "~c W1 (~b 20m | ~b 40m | ~b 15m) !~m FT8 ~d 2026-01-01-"
	got := plain(x.statusView(st, 80))
	assert.Equal(t, " QSO 1/1,234  · limit: ~c W1 (~b 20m | … · 1 marked · No QSOs match the pattern.", got)
	assert.LessOrEqual(t, lipgloss.Width(got), 80)

	// On a narrow screen the limit keeps a few characters and the line is
	// cut instead.
	got = plain(x.statusView(st, 40))
	assert.Equal(t, " QSO 1/1,234  · limit: ~c W1 (… · 1 mark", got)
}

func TestStatusSegmentStyles(t *testing.T) {
	for _, dark := range []bool{true, false} {
		st := defaultStyles(dark)
		assert.True(t, st.statusChip.GetReverse(), "dark=%t: the position is a reverse chip", dark)
		assert.True(t, st.statusChip.GetBold(), "dark=%t: the position chip is bold", dark)
		assert.Equal(t, badge, st.statusChip.GetForeground(), "dark=%t: the position chip is the badge color", dark)
		assert.Equal(t, purple, st.statusValue.GetForeground(), "dark=%t: the sort and limit values are purple", dark)
		assert.True(t, st.statusMarked.GetBold(), "dark=%t: the mark count is bold", dark)
		assert.Equal(t, st.indexMark.GetForeground(), st.statusMarked.GetForeground(), "dark=%t: the mark count is the marks' yellow", dark)
	}
}

func TestIndexStatusSegments(t *testing.T) {
	st := defaultStyles(true)
	x := loadedIndex(1234, 8)
	x.sort = logbook.Sort{Field: logbook.SortCountry, Reverse: true}
	x.limit = indexLimit{expr: logbook.All{}, text: "~b 20m"}
	x.marks[1] = true

	got := x.statusView(st, 80)
	assert.True(t, strings.HasPrefix(got, st.statusChip.Render(" QSO 1/1,234 ")), "the line starts with the position chip: %q", got)
	assert.Contains(t, got, st.muted.Render("sort: ")+st.statusValue.Render("reverse-country"), "the sort label is muted and its value purple")
	assert.Contains(t, got, st.muted.Render("limit: ")+st.statusValue.Render("~b 20m"), "the limit label is muted and its value purple")
	assert.Contains(t, got, st.statusMarked.Render("1 marked"), "the mark count is bold yellow")
	assert.Equal(t, 3, strings.Count(got, st.muted.Render(" · ")), "the separators are muted")
	assert.LessOrEqual(t, lipgloss.Width(got), 80)
}

func TestIndexViewTagsColumn(t *testing.T) {
	tags := []string{"sota", "POTA", "wwff", "iota"}
	for _, tt := range []struct {
		name   string
		format string
		width  int
		tags   []string
		row    string
	}{
		{name: "fixed left", format: "%-12T|%c", width: 20, tags: tags, row: "iota +3     |W1AW"},
		{name: "fixed right", format: "%12T|%c", width: 20, tags: tags, row: "     iota +3|W1AW"},
		{name: "fixed fits all", format: "%-22T|%c", width: 30, tags: tags, row: "iota, POTA, sota, wwff|W1AW"},
		{name: "flex", format: "%-*T|%c", width: 20, tags: tags, row: "iota, POTA +2  |W1AW"},
		{name: "natural", format: "%T|%c", width: 30, tags: tags, row: "iota, POTA, sota, wwff|W1AW"},
		{name: "no tags", format: "%-12T|%c", width: 20, row: "            |W1AW"},
		{name: "no tags flex", format: "%-*T|%c", width: 20, row: "               |W1AW"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			f, err := indexfmt.Parse(tt.format)
			require.NoError(t, err)
			q := logbook.QSO{ID: 1, Call: "W1AW", Tags: tt.tags}
			m := New(t.Context(), WithIndexFormat(f, indexfmt.Km))
			x := m.idx
			x.applyLoad(indexLoadedMsg{total: 1, rows: []logbook.QSO{q}})
			x.setHeight(1)

			lines := strings.Split(x.view(defaultStyles(true), tt.width, 4, false), "\n")

			require.Len(t, lines, 4)
			row := plain(lines[2])
			assert.Equal(t, tt.row+strings.Repeat(" ", tt.width-len(tt.row)), row)
			assert.NotContains(t, row, "…", "no tag is cut")
		})
	}
}

func TestIndexViewTagsColumnNumbered(t *testing.T) {
	f, err := indexfmt.Parse("%-*T|%c")
	require.NoError(t, err)
	q := logbook.QSO{ID: 1, Call: "W1AW", Tags: []string{"sota", "POTA", "wwff", "iota"}}
	m := New(t.Context(), WithIndexFormat(f, indexfmt.Km))
	x := m.idx
	x.applyLoad(indexLoadedMsg{total: 1, rows: []logbook.QSO{q}})
	x.setHeight(1)

	lines := strings.Split(x.view(defaultStyles(true), 22, 4, true), "\n")

	require.Len(t, lines, 4)
	assert.Equal(t, "1 iota, POTA +2  |W1AW", plain(lines[2]), "the flex width leaves out the number column")
}
