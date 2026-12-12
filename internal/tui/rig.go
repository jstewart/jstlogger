package tui

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jstewart/jstlogger/internal/rig"
)

// RigController changes the rig's settings.
type RigController interface {
	SetFreq(ctx context.Context, hz int64) error
	SetMode(ctx context.Context, mode string, passband int) error
}

// Option configures a Model built by New.
type Option func(*Model)

// WithRig connects the UI to the rig called name: it shows the rig status in
// the header and enables the rig modal, which sets the rig's frequency, mode
// and passband through c.
func WithRig(name string, c RigController) Option {
	return func(m *Model) {
		m.rigName = name
		m.rig = c
	}
}

// rigTimeout bounds each command sent to the rig controller.
const rigTimeout = 5 * time.Second

// rigResultMsg reports the outcome of the commands sent to the rig
// controller by the rig modal's apply numbered gen.
type rigResultMsg struct {
	gen int
	err error
}

// rigChange is the change the rig modal applies to the rig: the frequency
// when setFreq is true, and then the mode and passband when setMode is true.
type rigChange struct {
	setFreq  bool
	hz       int64
	setMode  bool
	mode     string
	passband int
}

// changes reports whether c changes anything.
func (c rigChange) changes() bool {
	return c.setFreq || c.setMode
}

// promptKind identifies the open input prompt, if any.
type promptKind int

const (
	promptNone promptKind = iota
	// promptJump asks for a QSO index row number.
	promptJump
	// promptLimit asks for the pattern that limits the QSO index.
	promptLimit
	// promptMark asks for a pattern of QSOs to mark.
	promptMark
	// promptUnmark asks for a pattern of QSOs to unmark.
	promptUnmark
	// promptSearch asks for a pattern to search the QSO index for, down
	// from the cursor.
	promptSearch
	// promptSearchReverse asks for a pattern to search the QSO index for,
	// up from the cursor.
	promptSearchReverse
	// promptTag asks for a tag to add to the marked QSOs.
	promptTag
	// promptUntag asks for a tag to remove from the marked QSOs.
	promptUntag
	// promptSave asks for the path of an ADIF file to save the marked QSOs
	// to.
	promptSave
	// promptConfirm asks a y/N question, Model.confirm, answered by a
	// single key press rather than typed input.
	promptConfirm
	// promptSort asks for the field to sort the QSO index by, answered by
	// a single key press.
	promptSort
	// promptSortReverse asks for the field to sort the QSO index by in
	// reverse, answered by a single key press.
	promptSortReverse
)

// rigState is the rig status as last reported by the rig events.
type rigState struct {
	state     rig.State
	haveState bool
	conn      rig.ConnectionChanged
	// downErr is why the rig last disconnected, kept while it reconnects
	// and cleared once it connects.
	downErr error
}

// isPatternPrompt reports whether the prompt of the given kind takes a
// pattern.
func isPatternPrompt(kind promptKind) bool {
	switch kind {
	case promptLimit, promptMark, promptUnmark, promptSearch, promptSearchReverse:
		return true
	}
	return false
}

// isKeyPrompt reports whether the prompt of the given kind is answered by a
// single key press rather than typed input.
func isKeyPrompt(kind promptKind) bool {
	switch kind {
	case promptConfirm, promptSort, promptSortReverse:
		return true
	}
	return false
}

// promptOpen reports whether an input prompt is capturing key presses.
func (m Model) promptOpen() bool {
	return m.prompt != promptNone
}

// newInput returns the text input used by the prompts and the rig modal,
// styled for a dark or a light background.
func newInput(dark bool) textinput.Model {
	ti := textinput.New()
	ti.SetStyles(inputStyles(dark))
	return ti
}

// inputStyles returns the text input styles for a dark or a light
// background. A static cursor keeps the prompt from scheduling blink ticks.
func inputStyles(dark bool) textinput.Styles {
	s := textinput.DefaultStyles(dark)
	s.Cursor.Blink = false
	return s
}

// openPrompt resets the input and opens the prompt of the given kind.
func (m Model) openPrompt(kind promptKind) (Model, tea.Cmd) {
	m.prompt = kind
	m.promptErr = nil
	m.input.Reset()
	takesPattern := isPatternPrompt(kind)
	m.promptKeys.HistoryPrev.SetEnabled(takesPattern)
	m.promptKeys.HistoryNext.SetEnabled(takesPattern)
	m.patterns.reset()
	switch kind {
	case promptJump:
		m.input.Prompt = "Jump to: "
		m.input.Placeholder = ""
	case promptLimit:
		m.input.Prompt = "Limit to QSOs matching: "
		m.input.Placeholder = ""
		// The current limit is there to edit.
		m.input.SetValue(m.idx.limit.text)
		m.input.CursorEnd()
	case promptMark:
		m.input.Prompt = "Mark QSOs matching: "
		m.input.Placeholder = ""
	case promptUnmark:
		m.input.Prompt = "Unmark QSOs matching: "
		m.input.Placeholder = ""
	case promptSearch, promptSearchReverse:
		m.input.Prompt = "Search for: "
		if kind == promptSearchReverse {
			m.input.Prompt = "Reverse search for: "
		}
		m.input.Placeholder = ""
		// The last search is there to edit.
		m.input.SetValue(m.idx.search.text)
		m.input.CursorEnd()
	case promptTag:
		m.input.Prompt = "Tag marked QSOs with: "
		m.input.Placeholder = ""
	case promptUntag:
		m.input.Prompt = "Remove tag from marked QSOs: "
		m.input.Placeholder = ""
	case promptSave:
		m.input.Prompt = "Save marked QSOs to: "
		m.input.Placeholder = ""
	}
	m.sizeInput()
	return m, m.input.Focus()
}

// closePrompt closes the open prompt or question.
func (m Model) closePrompt() Model {
	m.prompt = promptNone
	m.promptErr = nil
	m.confirm = nil
	m.input.Blur()
	return m
}

// sizeInput fits the input to the footer width.
func (m *Model) sizeInput() {
	m.input.SetWidth(max(m.width-m.styles.footer.GetHorizontalFrameSize()-lipgloss.Width(m.input.Prompt)-1, 1))
}

// updatePrompt handles a key press while a prompt is open. Every key goes to
// the prompt except submit, cancel and force quit. A y/N question or the
// sort prompt takes any key but force quit as its answer.
func (m Model) updatePrompt(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.promptKeys.Quit):
		return m, tea.Quit
	case key.Matches(msg, m.promptKeys.Help):
		return m.openHelp(), nil
	case m.prompt == promptConfirm:
		return m.answerConfirm(msg)
	case m.prompt == promptSort, m.prompt == promptSortReverse:
		return m.answerSort(msg)
	case key.Matches(msg, m.promptKeys.Cancel):
		return m.closePrompt(), nil
	case key.Matches(msg, m.promptKeys.Submit):
		return m.submitPrompt()
	case key.Matches(msg, m.promptKeys.HistoryPrev):
		if s, ok := m.patterns.prev(m.input.Value()); ok {
			m.input.SetValue(s)
			m.input.CursorEnd()
		}
		return m, nil
	case key.Matches(msg, m.promptKeys.HistoryNext):
		if s, ok := m.patterns.next(); ok {
			m.input.SetValue(s)
			m.input.CursorEnd()
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.input, cmd = m.input.Update(msg)
	return m, cmd
}

// submitPrompt parses the prompt input. On success it closes the prompt and
// returns a command that applies it, such as a QSO index query; on failure
// it keeps the prompt open and records the parse error.
func (m Model) submitPrompt() (Model, tea.Cmd) {
	var cmd tea.Cmd
	switch m.prompt {
	case promptJump:
		if err := m.jump(m.input.Value()); err != nil {
			m.promptErr = err
			return m, nil
		}
	case promptLimit, promptMark, promptUnmark, promptSearch, promptSearchReverse:
		var err error
		if cmd, err = m.submitPattern(m.prompt, m.input.Value()); err != nil {
			m.promptErr = err
			return m, nil
		}
		m.patterns.add(strings.TrimSpace(m.input.Value()))
	case promptTag, promptUntag:
		tag, add := m.input.Value(), m.prompt == promptTag
		return m.closePrompt().submitTag(tag, add)
	case promptSave:
		next, cmd, err := m.submitSave(m.input.Value())
		if err != nil {
			m.promptErr = err
			return m, nil
		}
		return next, cmd
	}
	return m.closePrompt(), cmd
}

// rigApplyCmd returns a command that applies ch to the rig through c, the
// frequency and then the mode, stopping at the first error, and reports the
// result as a rigResultMsg numbered gen.
func rigApplyCmd(ctx context.Context, c RigController, gen int, ch rigChange) tea.Cmd {
	return func() tea.Msg {
		if ch.setFreq {
			desc := "set frequency " + formatFreq(ch.hz)
			if err := rigCall(ctx, desc, func(ctx context.Context) error { return c.SetFreq(ctx, ch.hz) }); err != nil {
				return rigResultMsg{gen: gen, err: err}
			}
		}
		if ch.setMode {
			desc := "set mode " + ch.mode
			if ch.passband > 0 {
				desc += " " + strconv.Itoa(ch.passband)
			}
			if err := rigCall(ctx, desc, func(ctx context.Context) error { return c.SetMode(ctx, ch.mode, ch.passband) }); err != nil {
				return rigResultMsg{gen: gen, err: err}
			}
		}
		return rigResultMsg{gen: gen}
	}
}

// rigCall runs fn with a timeout derived from ctx. desc describes the command in the error.
func rigCall(ctx context.Context, desc string, fn func(ctx context.Context) error) error {
	ctx, cancel := context.WithTimeout(ctx, rigTimeout)
	defer cancel()
	if err := fn(ctx); err != nil {
		return fmt.Errorf("%s: %w", desc, err)
	}
	return nil
}

// promptView renders the open prompt and any parse error, or the open y/N
// question or sort prompt.
func (m Model) promptView() string {
	switch {
	case m.prompt == promptConfirm && m.confirm != nil:
		return m.confirm.question
	case m.prompt == promptSort, m.prompt == promptSortReverse:
		return sortQuestion(m.prompt == promptSortReverse)
	}
	lines := []string{m.input.View()}
	if m.promptErr != nil {
		lines = append(lines, m.styles.err.Render(m.promptErr.Error()))
	}
	return lipgloss.JoinVertical(lipgloss.Left, lines...)
}

// rigStatusView renders the connection indicator, rig name, frequency and
// mode. The indicator is one cell in every state, so the status keeps its
// width as the connection comes and goes; why the rig is disconnected is
// shown in the rig modal. The frequency and mode are shown stale unless the
// rig is connected. The passband is not shown: many Hamlib backends report
// a nominal width for the selected filter rather than the rig's real
// setting.
func (m Model) rigStatusView() string {
	s := m.rigState
	setting := "—"
	if s.haveState {
		setting = formatFreq(s.state.Freq) + " " + s.state.Mode
	}

	var indicator string
	switch s.conn.Status {
	case rig.Connected:
		setting = m.styles.rigFreq.Render(setting)
		indicator = m.styles.connected.Render("●")
	case rig.Disconnected:
		setting = m.styles.stale.Render(setting)
		indicator = m.styles.err.Render("○")
	default:
		setting = m.styles.stale.Render(setting)
		indicator = m.styles.muted.Render("◌")
	}
	return indicator + " " + m.rigName + "  " + setting
}

// formatFreq formats hz as megahertz with dotted grouping, e.g. 14.074.000.
func formatFreq(hz int64) string {
	return fmt.Sprintf("%d.%03d.%03d", hz/1_000_000, hz/1_000%1_000, hz%1_000)
}

// freqUnits maps unit suffixes to multipliers. Longer suffixes come first so
// "khz" is not mistaken for "hz".
var freqUnits = []struct {
	suffix string
	mult   float64
}{
	{"mhz", 1e6},
	{"khz", 1e3},
	{"hz", 1},
}

// parseFreq parses a frequency typed by the user and returns it in hertz. An
// optional hz, khz or mhz suffix sets the unit; without one, values below
// 1000 are megahertz, values below 1,000,000 are kilohertz and larger values
// are hertz. The dotted grouping written by formatFreq, e.g. 14.074.000, is
// also accepted, without a suffix.
func parseFreq(s string) (int64, error) {
	num := strings.ToLower(strings.TrimSpace(s))
	if num == "" {
		return 0, errors.New("enter a frequency")
	}
	if hz, ok := parseDottedFreq(num); ok {
		if hz <= 0 {
			return 0, fmt.Errorf("frequency %q must be positive", s)
		}
		return hz, nil
	}

	mult := 0.0
	for _, u := range freqUnits {
		if rest, ok := strings.CutSuffix(num, u.suffix); ok {
			num, mult = strings.TrimSpace(rest), u.mult
			break
		}
	}

	v, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return 0, fmt.Errorf("invalid frequency %q: %w", s, numErr(err))
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("invalid frequency %q", s)
	}

	if mult == 0 {
		switch {
		case v < 1e3:
			mult = 1e6
		case v < 1e6:
			mult = 1e3
		default:
			mult = 1
		}
	}

	hz := math.Round(v * mult)
	if hz <= 0 {
		return 0, fmt.Errorf("frequency %q must be positive", s)
	}
	if hz >= math.MaxInt64 {
		return 0, fmt.Errorf("frequency %q is too large", s)
	}
	return int64(hz), nil
}

// parseDottedFreq parses formatFreq's MHz.kHz.Hz grouping, such as
// 14.074.000, and reports whether s had that form. The last two groups must
// be exactly three digits.
func parseDottedFreq(s string) (int64, bool) {
	groups := strings.Split(s, ".")
	if len(groups) != 3 || len(groups[1]) != 3 || len(groups[2]) != 3 {
		return 0, false
	}
	var hz int64
	for _, g := range groups {
		if g == "" || strings.Trim(g, "0123456789") != "" {
			return 0, false
		}
		n, err := strconv.ParseInt(g, 10, 64)
		if err != nil || hz > (math.MaxInt64-n)/1000 {
			return 0, false
		}
		hz = hz*1000 + n
	}
	return hz, true
}

// parsePassband parses a passband in hertz typed by the user. A blank
// passband is 0, the rig's default for the mode.
func parsePassband(s string) (int, error) {
	t := strings.TrimSpace(s)
	if t == "" {
		return 0, nil
	}
	passband, err := strconv.Atoi(t)
	if err != nil {
		return 0, fmt.Errorf("invalid passband %q: %w", t, numErr(err))
	}
	if passband < 0 {
		return 0, fmt.Errorf("invalid passband %q: must not be negative", t)
	}
	return passband, nil
}

// numErr strips the strconv function and input from a parse error, which the
// caller already reports, leaving just the reason such as "invalid syntax".
func numErr(err error) error {
	if ne, ok := errors.AsType[*strconv.NumError](err); ok {
		return ne.Err
	}
	return err
}
