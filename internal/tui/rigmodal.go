package tui

import (
	"errors"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jstewart/jstlogger/internal/rig"
)

const (
	// rigModalTitle heads the rig modal, beside rigModalBadge.
	rigModalTitle = "rig"
	rigModalBadge = " esc cancel "
	// rigModalMinWidth is the narrowest the rig modal is drawn, in a body
	// at least that wide.
	rigModalMinWidth = 40
	// rigLabelWidth is the width of the rig modal's field labels.
	rigLabelWidth = len("Passband")
	// rigFocusMark marks the focused field of the rig modal.
	rigFocusMark = "▸ "
	// recentModesSize caps the modes the rig modal lists first.
	recentModesSize = 5
)

// rigField identifies a field of the rig modal.
type rigField int

const (
	rigFieldFreq rigField = iota
	rigFieldMode
	rigFieldPassband
	rigFieldCount
)

// rigModalKeyMap holds the keybindings of the open rig modal. Every other
// key goes to the focused field.
type rigModalKeyMap struct {
	Apply  key.Binding
	Cancel key.Binding
	// Next and Prev move to the next and previous field, round from the
	// last to the first.
	Next key.Binding
	Prev key.Binding
	// HistoryPrev and HistoryNext browse the frequency history. They are
	// enabled only while the frequency is focused.
	HistoryPrev key.Binding
	HistoryNext key.Binding
	// ModeUp and ModeDown move through the modes and Filter, which only
	// shows in the help, filters them by any text typed. They are enabled
	// only while the mode is focused.
	ModeUp   key.Binding
	ModeDown key.Binding
	Filter   key.Binding
	// Help opens the help modal; ? is typed into the field.
	Help key.Binding
	Quit key.Binding
}

var rigModalKeys = rigModalKeyMap{
	Apply:       key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "apply")),
	Cancel:      key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel")),
	Next:        key.NewBinding(key.WithKeys("tab"), key.WithHelp("tab/shift+tab", "next field")),
	Prev:        key.NewBinding(key.WithKeys("shift+tab")),
	HistoryPrev: key.NewBinding(key.WithKeys("up", "ctrl+p"), key.WithHelp("↑/ctrl+p", "prev freq")),
	HistoryNext: key.NewBinding(key.WithKeys("down", "ctrl+n"), key.WithHelp("↓/ctrl+n", "next freq")),
	ModeUp:      key.NewBinding(key.WithKeys("up", "ctrl+p"), key.WithHelp("↑/↓", "choose mode")),
	ModeDown:    key.NewBinding(key.WithKeys("down", "ctrl+n")),
	Filter:      key.NewBinding(key.WithKeys("type"), key.WithHelp("type", "filter modes")),
	Help:        helpKey(),
	Quit:        key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quit")),
}

func (k rigModalKeyMap) ShortHelp() []key.Binding {
	// Apply and cancel come first so a narrow window still shows them.
	return []key.Binding{k.Apply, k.Cancel, k.Next, k.HistoryPrev, k.ModeUp, k.Filter, k.Help}
}

func (k rigModalKeyMap) FullHelp() [][]key.Binding {
	return sectionKeys(k.sections())
}

func (k rigModalKeyMap) sections() []helpSection {
	return []helpSection{
		{"rig", []key.Binding{k.Apply, k.Cancel, k.Next, k.Prev, k.Help, k.Quit}},
		{"freq history", []key.Binding{k.HistoryPrev, k.HistoryNext}},
		{"mode list", []key.Binding{k.ModeUp, k.ModeDown, k.Filter}},
	}
}

// rigModal sets the rig's frequency, mode and passband, each a field
// filled in from the rig's state when it opens. Applying it sends the rig
// only the fields changed.
type rigModal struct {
	open  bool
	focus rigField
	freq  textinput.Model
	// mode lists the modes, the one highlighted chosen; its cursor is -1
	// while none is.
	mode     pickList
	passband textinput.Model

	// haveState is true when the fields were filled in from the rig's
	// state, which was initHz, initMode and initPassband.
	haveState    bool
	initHz       int64
	initMode     string
	initPassband string

	// err is the last parse or rig error, shown until the next apply.
	err error
	// pending is true while the change applying, numbered gen, is sent to
	// the rig.
	pending  bool
	gen      int
	applying rigChange
}

// newRigModal returns an open rig modal filled in from s, listing the
// recent modes first, its fields styled for a dark or a light background.
func newRigModal(s rigState, recent []string, dark bool) rigModal {
	r := rigModal{open: true, freq: newInput(dark), passband: newInput(dark)}
	r.freq.Prompt, r.freq.Placeholder = "", "14.074, 7074 kHz…"
	r.passband.Prompt, r.passband.Placeholder = "", "rig default"
	if s.haveState {
		r.haveState, r.initHz = true, s.state.Freq
		r.initMode = strings.ToUpper(s.state.Mode)
		r.freq.SetValue(formatFreq(s.state.Freq))
		r.freq.CursorEnd()
		if s.state.Passband > 0 {
			r.initPassband = strconv.Itoa(s.state.Passband)
			r.passband.SetValue(r.initPassband)
			r.passband.CursorEnd()
		}
	}
	common := codeOptions(recent)
	// A mode the rig reports that is not a Hamlib one is still offered.
	if r.initMode != "" && !slices.Contains(rig.Modes, r.initMode) && !slices.Contains(recent, r.initMode) {
		common = append(codeOptions([]string{r.initMode}), common...)
	}
	r.mode = newPickList(common, codeOptions(rig.Modes), r.initMode)
	if r.initMode == "" {
		r.mode.cursor = -1
	}
	return r
}

// modeValue returns the mode chosen, or "" when none is.
func (r rigModal) modeValue() string {
	items := r.mode.items()
	if r.mode.cursor < 0 || r.mode.cursor >= len(items) {
		return ""
	}
	return items[r.mode.cursor].Code
}

// setFocus focuses field f.
func (r *rigModal) setFocus(f rigField) tea.Cmd {
	r.focus = f
	r.freq.Blur()
	r.passband.Blur()
	switch f {
	case rigFieldFreq:
		return r.freq.Focus()
	case rigFieldPassband:
		return r.passband.Focus()
	}
	return nil
}

// keys returns the modal's keybindings, those of a field enabled only while
// it is focused, and only cancel and quit while a change is applying.
func (r rigModal) keys() rigModalKeyMap {
	k := rigModalKeys
	for _, b := range []*key.Binding{&k.HistoryPrev, &k.HistoryNext} {
		b.SetEnabled(r.focus == rigFieldFreq && !r.pending)
	}
	for _, b := range []*key.Binding{&k.ModeUp, &k.ModeDown, &k.Filter} {
		b.SetEnabled(r.focus == rigFieldMode && !r.pending)
	}
	for _, b := range []*key.Binding{&k.Apply, &k.Next, &k.Prev, &k.Help} {
		b.SetEnabled(!r.pending)
	}
	return k
}

// change returns the change to the rig the fields make. A blank frequency
// is no change when there was none to start with, and the frequency filled
// in is none when left as it is, even one parseFreq rejects such as 0 Hz.
// A new mode takes the rig's default passband unless the passband was
// edited too, since the one filled in is the old mode's; a new passband
// alone is sent with the mode.
func (r rigModal) change() (rigChange, error) {
	var ch rigChange
	switch freq := strings.TrimSpace(r.freq.Value()); {
	case r.haveState && freq == formatFreq(r.initHz):
	case freq != "" || r.haveState:
		hz, err := parseFreq(freq)
		if err != nil {
			return rigChange{}, err
		}
		if !r.haveState || hz != r.initHz {
			ch.setFreq, ch.hz = true, hz
		}
	}

	pbText := strings.TrimSpace(r.passband.Value())
	passband, err := parsePassband(pbText)
	if err != nil {
		return rigChange{}, err
	}
	pbEdited := pbText != r.initPassband
	mode := r.modeValue()
	if mode != r.initMode || pbEdited {
		if mode == "" {
			return rigChange{}, errors.New("choose a mode")
		}
		ch.setMode, ch.mode = true, mode
		if pbEdited {
			ch.passband = passband
		}
	}
	return ch, nil
}

// input sends msg, a key press or other input such as a paste, to the
// focused field. A paste into the mode filters the modes.
func (r *rigModal) input(msg tea.Msg) tea.Cmd {
	if r.pending {
		return nil
	}
	var cmd tea.Cmd
	switch r.focus {
	case rigFieldFreq:
		r.freq, cmd = r.freq.Update(msg)
	case rigFieldPassband:
		r.passband, cmd = r.passband.Update(msg)
	case rigFieldMode:
		switch msg := msg.(type) {
		case tea.KeyPressMsg:
			r.mode.update(msg)
		case tea.PasteMsg:
			if text := strings.Join(strings.Fields(msg.Content), " "); text != "" {
				r.mode.filter, r.mode.cursor = r.mode.filter+text, 0
			}
		}
	}
	return cmd
}

// addRecentMode returns recent with mode moved, or added, to the front,
// capped at recentModesSize.
func addRecentMode(recent []string, mode string) []string {
	out := []string{mode}
	for _, r := range recent {
		if r != mode && len(out) < recentModesSize {
			out = append(out, r)
		}
	}
	return out
}

// openRigModal opens the rig modal filled in from the rig's state, with the
// frequency focused.
func (m Model) openRigModal() (Model, tea.Cmd) {
	m.freqs.reset()
	m.rigModal = newRigModal(m.rigState, m.recentModes, m.styles.dark)
	return m, m.rigModal.setFocus(rigFieldFreq)
}

// updateRigModal handles a key press while the rig modal is open. Esc
// cancels and ctrl+c quits even while a change is applying, which ignores
// every other key.
func (m Model) updateRigModal(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	r := &m.rigModal
	k := r.keys()
	switch {
	case key.Matches(msg, k.Quit):
		return m, tea.Quit
	case key.Matches(msg, k.Cancel):
		m.rigModal = rigModal{}
		return m, nil
	case r.pending:
		return m, nil
	case key.Matches(msg, k.Help):
		return m.openHelp(), nil
	case key.Matches(msg, k.Apply):
		return m.applyRigModal()
	case key.Matches(msg, k.Next):
		return m, r.setFocus((r.focus + 1) % rigFieldCount)
	case key.Matches(msg, k.Prev):
		return m, r.setFocus((r.focus + rigFieldCount - 1) % rigFieldCount)
	case key.Matches(msg, k.HistoryPrev):
		if s, ok := m.freqs.prev(r.freq.Value()); ok {
			r.freq.SetValue(s)
			r.freq.CursorEnd()
		}
		return m, nil
	case key.Matches(msg, k.HistoryNext):
		if s, ok := m.freqs.next(); ok {
			r.freq.SetValue(s)
			r.freq.CursorEnd()
		}
		return m, nil
	}
	return m, r.input(msg)
}

// applyRigModal parses the rig modal's fields. A change is sent to the rig
// while the modal waits; no change closes it; a parse error shows in it.
func (m Model) applyRigModal() (Model, tea.Cmd) {
	r := &m.rigModal
	ch, err := r.change()
	if err != nil {
		r.err = err
		return m, nil
	}
	if !ch.changes() {
		m.rigModal = rigModal{}
		return m, nil
	}
	m.rigGen++
	r.gen, r.pending, r.applying, r.err = m.rigGen, true, ch, nil
	return m, rigApplyCmd(m.ctx, m.rig, m.rigGen, ch)
}

// applyRigResult handles the result of a change sent to the rig. The rig
// modal waiting for it closes on success, recording the frequency and mode
// sent in their histories, or shows the error. A result the modal is not
// waiting for, from before it was cancelled or reopened, is ignored, or
// shows in the footer while the modal is closed.
func (m Model) applyRigResult(msg rigResultMsg) Model {
	r := &m.rigModal
	switch {
	case !r.open:
		m.rigErr = msg.err
		return m
	case !r.pending || msg.gen != r.gen:
		return m
	}
	r.pending = false
	if msg.err != nil {
		r.err = msg.err
		return m
	}
	if r.applying.setFreq {
		m.freqs.add(formatFreq(r.applying.hz))
	}
	if r.applying.setMode {
		m.recentModes = addRecentMode(m.recentModes, r.applying.mode)
	}
	m.rigModal = rigModal{}
	return m
}

// rigRetryWidest is as long as the longest retry text: the backoff tops
// out at 30s, and "retrying now" is as long.
const rigRetryWidest = "retry in 30s"

// rigConnLines renders the rig's connection status and, while it is not
// connected, the reason and when it retries, wrapped to width cells. Each
// retry connects and disconnects again, so the reason stays while the rig
// reconnects, and it takes as many lines whatever the retry text; otherwise
// the lines below would jump on every attempt.
func (m Model) rigConnLines(width int) (status string, reason []string) {
	st, s := m.styles, m.rigState
	var retry string
	switch s.conn.Status {
	case rig.Connected:
		return fit(st.connected.Render(s.conn.Status.String()), width), nil
	case rig.Disconnected:
		status = st.err.Render(m.rigName + " not connected")
		// The delay is rounded so the line keeps its length, and so its
		// wrapping, from one attempt to the next.
		if d := s.conn.RetryIn.Round(time.Second); d > 0 {
			retry = "retry in " + d.String()
		}
	default:
		status = st.muted.Render(s.conn.Status.String())
		if s.downErr != nil {
			retry = "retrying now"
		}
	}
	if s.downErr == nil {
		return fit(status, width), wrapLines(st.muted, retry, width)
	}
	text := s.downErr.Error()
	if retry != "" {
		text += " · " + retry
	}
	reason = wrapLines(st.muted, text, width)
	for range len(wrapLines(st.muted, s.downErr.Error()+" · "+rigRetryWidest, width)) - len(reason) {
		reason = append(reason, "")
	}
	return fit(status, width), reason
}

// wrapLines wraps s to width cells, each line rendered in style, or returns
// nothing for an empty s.
func wrapLines(style lipgloss.Style, s string, width int) []string {
	if s == "" {
		return nil
	}
	lines := strings.Split(lipgloss.NewStyle().Width(width).Render(s), "\n")
	for i, l := range lines {
		lines[i] = fit(style.Render(strings.TrimRight(l, " ")), width)
	}
	return lines
}

// rigModeLines renders the modes, the one chosen highlighted, with a line
// between the recent modes and the rest, in width cells. While the mode is
// not focused, the list is dimmed and the chosen mode only stands out.
func (r rigModal) rigModeLines(st styles, width int) (lines []string, cursorLine int) {
	focused := r.focus == rigFieldMode
	items := r.mode.items()
	if len(items) == 0 {
		return []string{fit(st.muted.Render("no matches"), width)}, 0
	}
	for i, it := range items {
		if i == r.mode.sep() {
			lines = append(lines, fit(st.muted.Render(strings.Repeat("─", width)), width))
		}
		switch {
		case i == r.mode.cursor && focused:
			cursorLine = len(lines)
			lines = append(lines, st.cursor.Render(fit(it.Code, width)))
		case i == r.mode.cursor:
			cursorLine = len(lines)
			lines = append(lines, fit(st.label.Render(it.Code), width))
		case focused:
			lines = append(lines, fit(it.Code, width))
		default:
			lines = append(lines, fit(st.muted.Render(it.Code), width))
		}
	}
	return lines, cursorLine
}

// rigModalView renders the rig modal in a box fitting a body width by
// height cells: the title and badge, the connection status and why it is
// not connected, the fields, the focused one marked, with the modes below
// the mode, and any error or that a change is applying. The box keeps its
// size as the focus moves, the modes are filtered, a message comes and goes
// and the rig reconnects: a line is kept for the reason and one for the
// message, and either takes any more lines it needs from the modes. In a
// short body the modes, the reason and the error take fewer lines.
func (m Model) rigModalView(width, height int) string {
	st, r := m.styles, m.rigModal
	fw, fh := st.helpBox.GetHorizontalFrameSize(), st.helpBox.GetVerticalFrameSize()
	inner := max(min(max(width*3/5, rigModalMinWidth), width)-fw, 1)
	indent := lipgloss.Width(rigFocusMark) + rigLabelWidth + 2
	valueWidth := max(inner-indent, 1)

	badge := st.helpBadge.Render(rigModalBadge)
	title := st.label.Render(rigModalTitle) + st.muted.Render(" "+m.rigName)
	head := title + strings.Repeat(" ", max(inner-lipgloss.Width(title)-lipgloss.Width(badge), 1)) + badge
	status, reason := m.rigConnLines(inner)
	msg := r.messageLines(st, inner)
	modes, modesCursor := r.rigModeLines(st, valueWidth)
	// The title, status and fields always show.
	rows := layoutRigModal(max(height-fh-5, 0), len(reason), len(msg))

	row := func(f rigField, label, value string) string {
		mark, lab := strings.Repeat(" ", lipgloss.Width(rigFocusMark)), st.muted.Render(pad(label, rigLabelWidth))
		if r.focus == f {
			mark, lab = st.helpKey.Render(rigFocusMark), st.label.Render(pad(label, rigLabelWidth))
		}
		return mark + lab + "  " + value
	}
	inputView := func(in textinput.Model) string {
		in.SetWidth(max(valueWidth-1, 1))
		return in.View()
	}

	lines := append([]string{head, status}, padLines(reason, rows.reason)...)
	if rows.gapAbove {
		lines = append(lines, "")
	}
	lines = append(lines, row(rigFieldFreq, "Freq", inputView(r.freq)), row(rigFieldMode, "Mode", r.modeText(st)))
	start := max(min(modesCursor-rows.modes/2, len(modes)-rows.modes), 0)
	for _, l := range padLines(modes[start:], rows.modes) {
		lines = append(lines, strings.Repeat(" ", indent)+l)
	}
	lines = append(lines, row(rigFieldPassband, "Passband", inputView(r.passband)))
	if rows.gapBelow {
		lines = append(lines, "")
	}
	lines = append(lines, padLines(msg, rows.msg)...)
	for i, l := range lines {
		lines[i] = fit(l, inner)
	}
	return st.helpBox.Render(strings.Join(lines, "\n"))
}

// rigModalRows is how many rows of the rig modal each part of it takes
// besides the title, status and fields.
type rigModalRows struct {
	reason, modes, msg int
	// gapAbove and gapBelow report that a blank row shows above the fields
	// and below them.
	gapAbove, gapBelow bool
}

// layoutRigModal shares out room rows between a reason and a message, of
// so many lines each, the modes and the gaps: a line for the message and
// then one for the reason come first. The reason line and the modes take
// the same rows however long the reason is and however many modes match the
// filter, and a reason or message longer than a line takes its extra lines
// from the modes rather than growing the box. The first line of a message
// shows even when there is no room.
func layoutRigModal(room, reasonLines, msgLines int) rigModalRows {
	var rows rigModalRows
	take := func(n int) int {
		n = min(n, room)
		room -= n
		return n
	}
	rows.msg = take(1)
	rows.reason = take(1)
	rows.modes = take(pickListHeight)
	rows.gapAbove, rows.gapBelow = room > 0, room > 1

	extraReason := min(max(reasonLines-rows.reason, 0), rows.modes)
	rows.reason += extraReason
	rows.modes -= extraReason
	if msgLines > 0 {
		rows.msg = max(rows.msg, 1)
	}
	extraMsg := min(max(msgLines-rows.msg, 0), rows.modes)
	rows.msg += extraMsg
	rows.modes -= extraMsg
	return rows
}

// padLines returns the first n of lines, followed by blank lines when there
// are fewer.
func padLines(lines []string, n int) []string {
	out := make([]string, n)
	copy(out, lines)
	return out
}

// messageLines renders the modal's error, wrapped to width cells, or that a
// change is applying; none when there is neither.
func (r rigModal) messageLines(st styles, width int) []string {
	switch {
	case r.pending:
		return []string{st.muted.Render("applying…")}
	case r.err != nil:
		return wrapLines(st.err, r.err.Error(), width)
	}
	return nil
}

// modeText renders the value of the mode field: the mode, or a dash when
// there is none, followed while the field has the focus by the filter typed
// so far or a hint to type one.
func (r rigModal) modeText(st styles) string {
	text := r.modeValue()
	if text == "" {
		text = st.muted.Render("—")
	}
	if r.focus != rigFieldMode {
		return text
	}
	if r.mode.filter == "" {
		return text + st.muted.Render("  type to filter")
	}
	return text + st.muted.Render("  filter: ") + r.mode.filter
}
