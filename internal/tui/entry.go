package tui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textarea"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/jstewart/jstlogger/internal/adif"
	"github.com/jstewart/jstlogger/internal/editor"
	"github.com/jstewart/jstlogger/internal/logbook"
	"github.com/jstewart/jstlogger/internal/qsoentry"
	"github.com/jstewart/jstlogger/internal/rig"
)

// entryTimes are the time fields, which the clock fills in live mode.
var entryTimes = []qsoentry.Field{qsoentry.Date, qsoentry.TimeOn, qsoentry.DateOff, qsoentry.TimeOff}

// entryRigFields are the fields the rig fills in live mode.
var entryRigFields = []qsoentry.Field{qsoentry.Mode, qsoentry.Submode, qsoentry.Freq, qsoentry.Band}

// The layouts of the dates and times the clock fills in.
const (
	entryDateLayout = "2006-01-02"
	entryTimeLayout = "15:04:05"
)

// msgDiscardEntry asks before closing the New QSO screen on unsaved changes.
const msgDiscardEntry = "Discard the unsaved QSO? (y/N)"

// msgDiscardEdit asks before closing the screen on unsaved changes to an
// edited QSO.
const msgDiscardEdit = "Discard changes to this QSO? (y/N)"

// entry is the New QSO screen, shown in the body in place of the index.
type entry struct {
	open bool
	// gen numbers the openings of the screen, so a clock tick from an
	// earlier one is dropped.
	gen int
	tab entryTab
	// wheeled reports whether the wheel has scrolled the form, to show
	// scroll lines down from its top, since the last key press. Otherwise
	// the form scrolls to show the focused field.
	wheeled bool
	scroll  int
	// list is the list the picker with focus opened, while it is open.
	list pickList
	// editing reports whether the screen edits orig, a stored QSO, rather
	// than logging a new one. An edit is always in post mode: the rig is
	// never applied to it.
	editing bool
	orig    logbook.QSO
	// live reports whether the screen is in live mode, where the clock
	// fills in the times and the rig the freq, band and mode, rather than
	// post mode, where every field is typed by hand.
	live bool
	// onLocked reports whether the time on has stopped following the
	// clock in live mode, as it does once the call is typed.
	onLocked bool
	// hand marks the rig fields edited by hand, which stop following the
	// rig until it is synced again.
	hand [qsoentry.FieldCount]bool
	// dataMode and dataSubmode are the data mode last in the form, which
	// a rig in a packet mode is taken to carry.
	dataMode, dataSubmode string
	// focus is the field with focus, on the open tab.
	focus qsoentry.Field
	// w holds the form's widgets. Copies of the Model share them, which
	// keeps a copy small; newEntry gives a fresh set, so a form opened
	// again never shares them with one held from before.
	w *entryWidgets
	// stations are the station profiles the station picker picks from.
	stations []qsoentry.Station
	// base is the form as opened or last saved. The form has unsaved
	// changes when it differs.
	base qsoentry.Form
	// rst is the report last filled in by default. A report that still
	// equals it has not been typed, so the next default replaces it.
	rst string
	// band and bandRX are the bands last filled in from the freqs. A band
	// that still equals them has not been typed.
	band, bandRX string
	// dxccLookup looks up the DXCC entity of the call; nil fills in none.
	dxccLookup DXCCLookup
	// dxcc holds the DXCC entity, continent and zones last filled in from
	// the call, in the order of dxccFields. A value that still equals
	// them has not been typed.
	dxcc [4]string
	// errs holds the errors of the last save that failed validation, kept
	// up to date as the form changes, until a save succeeds.
	errs qsoentry.Errors
	// tags are the logbook's tags, which complete the tags field.
	tags []string
	// lotw is the LoTW lookup for the base callsign of the call.
	lotw lotwCache
	// worked is the worked-before panel for the call.
	worked workedBefore
	// callbook is the lookup of the call's name, QTH, grid, state, county
	// and email.
	callbook callbookLookup
	// saving reports whether a save is under way.
	saving bool
	// now returns the current time, which the short forms of the dates
	// and times, such as t and n, count from.
	now func() time.Time
	// msg is shown on the status line until the next key press, and err,
	// the last save or tag load error, until the next save.
	msg string
	err error
}

// entryTagsMsg carries the logbook's tags, or the error loading them.
type entryTagsMsg struct {
	tags []string
	err  error
}

// entryTickMsg ticks the clock of the New QSO screen's opening gen.
type entryTickMsg struct {
	gen int
}

// entryEditedMsg reports that the editor opened on field f of the New QSO
// screen's opening gen has exited, with the error running it, if any. The
// edited text is in the file at path.
type entryEditedMsg struct {
	gen   int
	field qsoentry.Field
	path  string
	err   error
}

// entryWidgets holds the New QSO form's widgets, one for each field, of the
// kind the field uses: a text input for each field typed on one line, a
// text area for each in entryMultiLine and a picker for each in
// entryPicked. Each is at the field's entrySlots index in its slice.
type entryWidgets struct {
	inputs  []textinput.Model
	areas   []textarea.Model
	pickers []picker
}

// entrySlots maps each field to the index of its widget in the slice for
// its kind.
var entrySlots = func() (slots [qsoentry.FieldCount]int) {
	var inputs, areas, pickers int
	for f := range qsoentry.FieldCount {
		switch {
		case isMultiLine(f):
			slots[f], areas = areas, areas+1
		case isPicked(f):
			slots[f], pickers = pickers, pickers+1
		default:
			slots[f], inputs = inputs, inputs+1
		}
	}
	return slots
}()

// input returns the text input of field f, which must be typed on one line.
func (e *entry) input(f qsoentry.Field) *textinput.Model {
	if isMultiLine(f) || isPicked(f) {
		panic(fmt.Sprintf("tui: %s has no text input", entryLabels[f]))
	}
	return &e.w.inputs[entrySlots[f]]
}

// area returns the text area of field f, which must be in entryMultiLine.
func (e *entry) area(f qsoentry.Field) *textarea.Model {
	if !isMultiLine(f) {
		panic(fmt.Sprintf("tui: %s has no text area", entryLabels[f]))
	}
	return &e.w.areas[entrySlots[f]]
}

// picker returns the picker of field f, which must be in entryPicked.
func (e *entry) picker(f qsoentry.Field) *picker {
	if !isPicked(f) {
		panic(fmt.Sprintf("tui: %s has no picker", entryLabels[f]))
	}
	return &e.w.pickers[entrySlots[f]]
}

// newEntry returns the New QSO screen, closed, with an empty form and a
// fresh set of widgets styled for a dark or a light background.
func newEntry(dark bool) entry {
	e := entry{now: time.Now, w: &entryWidgets{
		inputs:  make([]textinput.Model, int(qsoentry.FieldCount)-len(entryMultiLine)-len(entryPicked)),
		areas:   make([]textarea.Model, len(entryMultiLine)),
		pickers: make([]picker, len(entryPicked)),
	}}
	// The options picked from start with none.
	none := func(options []adif.Enum) []adif.Enum { return append([]adif.Enum{{}}, options...) }
	*e.picker(qsoentry.Mode) = newPicker(none(modeOptions(adif.Modes())))
	*e.picker(qsoentry.Submode) = newPicker(none(nil))
	*e.picker(qsoentry.PropMode) = newPicker(none(adif.PropModes()))
	*e.picker(qsoentry.AntPath) = newPicker(none(adif.AntPaths()))
	*e.picker(qsoentry.QSLSentVia) = newPicker(none(adif.QSLSentVias()))
	for _, f := range []qsoentry.Field{qsoentry.QSLSent, qsoentry.LoTWSent, qsoentry.EQSLSent, qsoentry.ClubLogSent} {
		*e.picker(f) = newPicker(none(adif.QSLSentStatuses()))
	}
	for _, f := range entryMultiLine {
		*e.area(f) = newArea(dark)
	}
	e.area(qsoentry.QSLMsg).SetHeight(entryQSLMsgHeight)
	for f := range qsoentry.FieldCount {
		if isMultiLine(f) || isPicked(f) {
			continue
		}
		in := newInput(dark)
		in.Prompt = ""
		in.Placeholder = entryPlaceholders[f]
		*e.input(f) = in
	}
	tags := e.input(qsoentry.Tags)
	tags.ShowSuggestions = true
	// Tab moves to the next field, so right accepts a suggestion.
	tags.KeyMap.AcceptSuggestion = key.NewBinding(key.WithKeys("right"))
	return e
}

// entryMultiLine are the fields typed on many lines rather than one.
var entryMultiLine = []qsoentry.Field{qsoentry.Notes, qsoentry.QSLMsg}

// entryEditorFields are the fields that ctrl+g opens in the user's editor:
// the long text ones.
var entryEditorFields = []qsoentry.Field{qsoentry.Comment, qsoentry.Notes, qsoentry.QSLMsg}

// entryQSLMsgHeight is the height of the QSL message field, in lines. The
// notes take the height of the Notes tab instead.
const entryQSLMsgHeight = 3

// isMultiLine reports whether field f is typed on many lines.
func isMultiLine(f qsoentry.Field) bool {
	return slices.Contains(entryMultiLine, f)
}

// newArea returns a multi-line field: lines of text with no prompt or line
// numbers, styled for a dark or a light background.
func newArea(dark bool) textarea.Model {
	ta := textarea.New()
	ta.Prompt = ""
	ta.ShowLineNumbers = false
	ta.SetStyles(areaStyles(dark))
	return ta
}

// areaStyles returns the text area styles for a dark or a light
// background. A static cursor schedules no blink ticks, and the line with
// the cursor looks like the others.
func areaStyles(dark bool) textarea.Styles {
	s := textarea.DefaultStyles(dark)
	s.Cursor.Blink = false
	s.Focused.CursorLine = s.Focused.Text
	return s
}

// setDark restyles the screen's text inputs and areas for a dark or a
// light background.
func (e *entry) setDark(dark bool) {
	for i := range e.w.inputs {
		e.w.inputs[i].SetStyles(inputStyles(dark))
	}
	for i := range e.w.areas {
		e.w.areas[i].SetStyles(areaStyles(dark))
	}
}

// value returns the value of field f: its text, or the option picked.
func (e *entry) value(f qsoentry.Field) string {
	switch {
	case isMultiLine(f):
		return e.area(f).Value()
	case isPicked(f):
		return e.picker(f).value()
	}
	return e.input(f).Value()
}

// setValue sets the value of field f to v. A picked field already showing v
// keeps its option, which matters when two share a name, as station
// profiles may; one with no option v picks none, or failing that keeps its
// option.
func (e *entry) setValue(f qsoentry.Field, v string) {
	switch {
	case isMultiLine(f):
		e.area(f).SetValue(v)
	case isPicked(f):
		if strings.EqualFold(e.picker(f).value(), v) {
			return
		}
		if !e.picker(f).set(v) {
			e.picker(f).set("")
		}
	default:
		e.input(f).SetValue(v)
	}
}

// submodes returns the submodes offered for the mode picked, with none
// first.
func (e *entry) submodes() []adif.Enum {
	return append([]adif.Enum{{}}, modeOptions(adif.Submodes(e.picker(qsoentry.Mode).value()))...)
}

// modeOptions returns the modes or submodes named, each with what it is
// when its name doesn't say.
func modeOptions(names []string) []adif.Enum {
	out := make([]adif.Enum, len(names))
	for i, n := range names {
		out[i] = adif.Enum{Code: n, Description: adif.DescribeMode(n)}
	}
	return out
}

// form returns the values in the form.
func (e *entry) form() qsoentry.Form {
	var f qsoentry.Form
	for k := range qsoentry.FieldCount {
		f[k] = e.value(k)
	}
	return f
}

// setForm puts f's values in the form. Reports, bands and DXCC values that
// match what the mode, freqs and call would fill in are replaced as if
// filled in. While editing, a picked value that is none of its picker's
// options is added to them. The callbook lookup under way is canceled and
// the form's values are its own, not filled in from the callbook.
func (e *entry) setForm(f qsoentry.Form) {
	for k := range qsoentry.FieldCount {
		if k == qsoentry.Submode {
			// The submodes offered follow the mode, set before.
			e.picker(k).setOptions(e.submodes())
		}
		e.setValue(k, f[k])
		if e.editing && isPicked(k) && !strings.EqualFold(e.value(k), f[k]) {
			// A stored value that is none of the options, such as an old
			// mode or a station no longer configured, is offered as it is
			// rather than dropped.
			e.picker(k).offer(f[k])
		}
	}
	e.rst = qsoentry.DefaultRST(e.value(qsoentry.Mode), e.value(qsoentry.Submode))
	e.band = freqBand(f[qsoentry.Freq])
	e.bandRX = freqBand(f[qsoentry.FreqRX])
	e.dxcc = entityValues(e.dxccLookup, f[qsoentry.Call])
	e.callbook.reset()
	e.setTagSuggestions()
}

// freqBand returns the band of the freq s, or "" when s is not a freq in a
// band.
func freqBand(s string) string {
	hz, err := qsoentry.ParseFreq(s)
	if err != nil {
		return ""
	}
	band, _ := logbook.BandForFreq(hz)
	return band
}

// readOnly reports whether field f can't be edited: the times in live mode.
func (e *entry) readOnly(f qsoentry.Field) bool {
	return e.live && slices.Contains(entryTimes, f)
}

// setOn sets the date and time on to t.
func (e *entry) setOn(t time.Time) {
	t = t.UTC()
	e.input(qsoentry.Date).SetValue(t.Format(entryDateLayout))
	e.input(qsoentry.TimeOn).SetValue(t.Format(entryTimeLayout))
}

// tickClock sets the date and time on to now while they follow the clock.
func (e *entry) tickClock(now time.Time) {
	if e.live && !e.onLocked {
		e.setOn(now)
	}
}

// followCall locks the time on at now once a call is typed in live mode,
// and starts the timing over when the call is cleared.
func (e *entry) followCall(before, after qsoentry.Form, now time.Time) {
	had, has := strings.TrimSpace(before[qsoentry.Call]) != "", strings.TrimSpace(after[qsoentry.Call]) != ""
	if !e.live || had == has {
		return
	}
	e.onLocked = has
	e.setOn(now)
}

// followsRig reports whether field f follows the rig: a rig field not
// edited by hand, in live mode.
func (e *entry) followsRig(f qsoentry.Field) bool {
	return e.live && slices.Contains(entryRigFields, f) && !e.hand[f]
}

// markHand marks field f, just edited by hand, as no longer following the
// rig. The mode and submode go together.
func (e *entry) markHand(f qsoentry.Field) {
	switch f {
	case qsoentry.Mode, qsoentry.Submode:
		e.hand[qsoentry.Mode], e.hand[qsoentry.Submode] = true, true
	case qsoentry.Freq, qsoentry.Band:
		e.hand[f] = true
	}
}

// syncRig fills in the rig fields that follow the rig from its state s, and
// what follows from them: the band and the default reports.
func (e *entry) syncRig(s rig.State) {
	before := e.form()
	if e.followsRig(qsoentry.Freq) {
		e.input(qsoentry.Freq).SetValue(logbook.FormatFreqMHz(s.Freq))
	}
	if e.followsRig(qsoentry.Mode) {
		mode, submode := qsoentry.RigMode(s.Mode, e.dataMode, e.dataSubmode)
		e.picker(qsoentry.Mode).set(mode)
		e.picker(qsoentry.Submode).setOptions(e.submodes())
		e.picker(qsoentry.Submode).set(submode)
	}
	band := e.input(qsoentry.Band).Value()
	e.fillIn(before, e.form())
	if e.followsRig(qsoentry.Band) {
		// A band typed before a sync gives way even when the freq is
		// unchanged.
		band = freqBand(e.input(qsoentry.Freq).Value())
		e.band = band
	}
	e.input(qsoentry.Band).SetValue(band)
}

// unsaved reports whether the form holds values typed or picked since it
// was opened or last saved. In live mode, the values the clock and the rig
// fill in don't count, nor do the default reports. Dates and times are
// compared as read, so t is no change from today's date.
func (e *entry) unsaved() bool {
	f, b := e.form(), e.base
	for k := range qsoentry.FieldCount {
		if e.filledIn(k, f[k]) {
			f[k], b[k] = "", ""
		}
		if slices.Contains(entryTimes, k) {
			f[k], b[k] = qsoentry.Canonical(k, f[k], e.now()), qsoentry.Canonical(k, b[k], e.now())
		}
	}
	return f != b
}

// filledIn reports whether v, the value of field f, was filled in rather
// than typed in live mode: by the clock, by the rig or as the default
// report.
func (e *entry) filledIn(f qsoentry.Field, v string) bool {
	isRST := f == qsoentry.RSTSent || f == qsoentry.RSTRcvd
	return e.readOnly(f) || e.followsRig(f) || e.live && isRST && v == e.rst
}

// copies reports whether the blank off fields copy the on fields: in post
// mode, for a new QSO. Live mode fills in the times from the clock, and an
// edited QSO keeps its own.
func (e *entry) copies() bool {
	return !e.live && !e.editing
}

// withOff returns f with its blank off fields filled in from the on fields
// while they copy them. The date off is filled in only with a time off,
// which it needs.
func (e *entry) withOff(f qsoentry.Form) qsoentry.Form {
	if !e.copies() {
		return f
	}
	dateOff, timeOff := f.OffDefaults(e.now())
	if strings.TrimSpace(f[qsoentry.TimeOff]) == "" {
		f[qsoentry.TimeOff] = timeOff
	}
	if strings.TrimSpace(f[qsoentry.DateOff]) == "" && strings.TrimSpace(f[qsoentry.TimeOff]) != "" {
		f[qsoentry.DateOff] = dateOff
	}
	return f
}

// offCopy returns what off field f copies from the on fields, shown muted
// in its place while it is blank, or "" when it copies nothing.
func (e *entry) offCopy(f qsoentry.Field) string {
	if !e.copies() || strings.TrimSpace(e.value(f)) != "" {
		return ""
	}
	dateOff, timeOff := e.form().OffDefaults(e.now())
	switch f {
	case qsoentry.DateOff:
		return dateOff
	case qsoentry.TimeOff:
		return timeOff
	}
	return ""
}

// defaultDate fills in today's date in an empty date while the off fields
// copy, as the form's own value rather than an unsaved change. The time on
// is left for the user, so no QSO is saved at a time nobody entered.
func (e *entry) defaultDate() {
	if !e.copies() || strings.TrimSpace(e.value(qsoentry.Date)) != "" {
		return
	}
	today := e.now().UTC().Format(qsoentry.DateLayout)
	e.input(qsoentry.Date).SetValue(today)
	e.base[qsoentry.Date] = today
}

// canonicalize rewrites the dates and times that can be edited in their
// canonical layouts.
func (e *entry) canonicalize() {
	for _, f := range entryTimes {
		if !e.readOnly(f) {
			in := e.input(f)
			in.SetValue(qsoentry.Canonical(f, in.Value(), e.now()))
		}
	}
}

// focusField gives field f focus, with the cursor at the end of its value,
// closing any list open.
func (e *entry) focusField(f qsoentry.Field) tea.Cmd {
	e.list.open = false
	if f != e.focus && slices.Contains(entryTimes, e.focus) && !e.readOnly(e.focus) {
		// A date or time left shows what it was read as, so a mistake
		// shows before the save.
		in := e.input(e.focus)
		in.SetValue(qsoentry.Canonical(e.focus, in.Value(), e.now()))
	}
	switch {
	case isMultiLine(e.focus):
		e.area(e.focus).Blur()
	case !isPicked(e.focus):
		e.input(e.focus).Blur()
	}
	e.focus = f
	switch {
	case isPicked(f):
		return nil
	case isMultiLine(f):
		return e.area(f).Focus()
	}
	e.input(f).CursorEnd()
	return e.input(f).Focus()
}

// openEntry opens the New QSO screen on a form empty but for the Station
// tab, filled in from the first station profile, starts its clock and loads
// the logbook's tags. The screen opens in live mode when the rig is
// connected, and in post mode otherwise.
func (m Model) openEntry() (Model, tea.Cmd) {
	e := newEntry(m.styles.dark)
	e.now = m.now
	e.dxccLookup = m.dxcc
	e.setStations(m.stations)
	// The profile's values are the form's own, not unsaved changes.
	e.base = e.form()
	e.open = true
	e.gen = m.entry.gen + 1
	e.tags = m.entry.tags
	e.dataMode, e.dataSubmode = m.entry.dataMode, m.entry.dataSubmode
	e.live = m.rig != nil && m.rigState.conn.Status == rig.Connected
	focus := qsoentry.Date
	if e.live {
		focus = qsoentry.Call
		e.tickClock(m.now())
		if m.rigState.haveState {
			e.syncRig(m.rigState.state)
		}
	}
	e.defaultDate()
	cmd := e.focusField(focus)
	m.entry = e
	return m, tea.Batch(cmd, loadTagsCmd(m.ctx, m.logbook), m.entryTickCmd())
}

// closeEntry closes the New QSO screen, discarding the form and canceling
// its callbook lookup. The tags are kept to complete the tags field when it
// opens again, and the last data mode for a rig in a packet mode.
func (m Model) closeEntry() Model {
	old := m.entry
	old.callbook.stop()
	m.entry = newEntry(m.styles.dark)
	m.entry.gen, m.entry.tags = old.gen, old.tags
	m.entry.dataMode, m.entry.dataSubmode = old.dataMode, old.dataSubmode
	return m
}

// applyRigState fills in the New QSO screen's rig fields from the rig's
// state s, when the screen is open in live mode.
func (m *Model) applyRigState(s rig.State) {
	if !m.entry.open || !m.entry.live {
		return
	}
	m.entry.syncRig(s)
	m.revalidateEntry()
}

// entryTickCmd returns a command that ticks the New QSO screen's clock at
// the start of the next second.
func (m Model) entryTickCmd() tea.Cmd {
	gen, now := m.entry.gen, m.now()
	return m.tick(now.Truncate(time.Second).Add(time.Second).Sub(now), func(time.Time) tea.Msg {
		return entryTickMsg{gen: gen}
	})
}

// tickEntry moves the New QSO screen's clock on and schedules the next
// tick. A tick for a closed screen, or an earlier opening, stops.
func (m Model) tickEntry(msg entryTickMsg) (Model, tea.Cmd) {
	if !m.entry.open || msg.gen != m.entry.gen {
		return m, nil
	}
	m.entry.tickClock(m.now())
	m.revalidateEntry()
	return m, m.entryTickCmd()
}

// toggleLive switches the New QSO screen between live and post mode. Post
// mode keeps the times and the rig's values for editing. Live mode starts
// the clock again, or with a call typed, locks the time on, filling it in
// if empty, and fills in the rig fields from the rig's last state.
func (m Model) toggleLive() (Model, tea.Cmd) {
	e := &m.entry
	if e.live {
		// The values filled in become the form's own, not unsaved
		// changes, as post mode takes them over.
		f := e.form()
		for k := range qsoentry.FieldCount {
			if e.filledIn(k, f[k]) {
				e.base[k] = f[k]
			}
		}
	}
	e.live = !e.live
	if !e.live {
		e.defaultDate()
		return m, nil
	}
	e.onLocked = strings.TrimSpace(e.input(qsoentry.Call).Value()) != ""
	if !e.onLocked || e.input(qsoentry.Date).Value() == "" || e.input(qsoentry.TimeOn).Value() == "" {
		e.setOn(m.now())
	}
	if m.rigState.haveState {
		e.syncRig(m.rigState.state)
	}
	m.revalidateEntry()
	if e.readOnly(e.focus) {
		return m, e.focusField(qsoentry.Call)
	}
	return m, nil
}

// loadTagsCmd returns a command that loads the logbook's tag names.
func loadTagsCmd(ctx context.Context, s logbook.Store) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, logbookTimeout)
		defer cancel()
		tags, err := s.Tags(ctx)
		if err != nil {
			return entryTagsMsg{err: fmt.Errorf("load tags: %w", err)}
		}
		names := make([]string, len(tags))
		for i, t := range tags {
			names[i] = t.Name
		}
		return entryTagsMsg{tags: names}
	}
}

// applyTags keeps the logbook's tags for completing the tags field.
func (e *entry) applyTags(msg entryTagsMsg) {
	if msg.err != nil {
		e.err = msg.err
		return
	}
	e.tags = msg.tags
	e.setTagSuggestions()
}

// setTagSuggestions offers each tag not yet in the tags field to complete
// the tag being typed after the last comma.
func (e *entry) setTagSuggestions() {
	in := e.input(qsoentry.Tags)
	v := in.Value()
	head := v[:strings.LastIndex(v, ",")+1]
	tail := v[len(head):]
	head += tail[:len(tail)-len(strings.TrimLeft(tail, " "))]
	var given []string
	for t := range strings.SplitSeq(head, ",") {
		given = append(given, strings.TrimSpace(t))
	}
	var sugs []string
	for _, t := range e.tags {
		if !slices.ContainsFunc(given, func(g string) bool { return strings.EqualFold(g, t) }) {
			sugs = append(sugs, head+t)
		}
	}
	in.SetSuggestions(sugs)
}

// entryKeyHandler handles a key press on the New QSO screen if it is one of
// its keys, and reports whether it was. A key it matches is handled even
// when it does nothing, such as alt+6 while the satellite tab is hidden.
type entryKeyHandler func(m Model, msg tea.KeyPressMsg) (Model, tea.Cmd, bool)

// entryKeyHandlers are tried in turn on a key press that reaches the form,
// the first to match handling it. The order decides between keys bound to
// more than one function.
var entryKeyHandlers = []entryKeyHandler{
	Model.entryFormKey,
	Model.entryTabKey,
	Model.entryRigKey,
}

// updateEntry handles a key press on the New QSO screen.
func (m Model) updateEntry(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	k, e := m.entryKeys, &m.entry
	e.msg = ""
	// A key press scrolls the form back to the focused field.
	e.wheeled = false
	switch {
	case key.Matches(msg, k.Quit):
		return m, tea.Quit
	case e.saving:
		// Other keys wait for the save, so it lands on the form it saved.
		return m, nil
	case key.Matches(msg, k.Help):
		return m.openHelp(), nil
	case e.list.open && !key.Matches(msg, pickListKeys.Leave):
		return m.updateList(msg)
	}
	for _, h := range entryKeyHandlers {
		if next, cmd, ok := h(m, msg); ok {
			return next, cmd
		}
	}
	return m.entryFieldKey(msg)
}

// entryFormKey handles the keys that save or close the form.
func (m Model) entryFormKey(msg tea.KeyPressMsg) (Model, tea.Cmd, bool) {
	k := m.entryKeys
	switch {
	case key.Matches(msg, k.Save):
		next, cmd := m.saveEntry(false)
		return next, cmd, true
	case key.Matches(msg, k.SaveClose):
		next, cmd := m.saveEntry(true)
		return next, cmd, true
	case key.Matches(msg, k.Close):
		return m.closeEntryOrAsk(), nil, true
	}
	return m, nil, false
}

// closeEntryOrAsk closes the form, first asking whether to discard it when
// it has unsaved changes.
func (m Model) closeEntryOrAsk() Model {
	e := &m.entry
	if !e.unsaved() {
		return m.closeEntry()
	}
	question := msgDiscardEntry
	if e.editing {
		question = msgDiscardEdit
	}
	return m.askConfirm(question, func(m Model) (Model, tea.Cmd) {
		return m.closeEntry(), nil
	})
}

// entryTabKey handles the keys that move between the form's tabs.
func (m Model) entryTabKey(msg tea.KeyPressMsg) (Model, tea.Cmd, bool) {
	k, e := m.entryKeys, &m.entry
	switch {
	case key.Matches(msg, k.NextTab):
		return m, e.stepTab(1), true
	case key.Matches(msg, k.PrevTab):
		return m, e.stepTab(-1), true
	case key.Matches(msg, k.GoTab):
		// The keys are alt+1 onward, numbering the tabs shown.
		n, _ := strconv.Atoi(strings.TrimPrefix(msg.String(), "alt+"))
		if ts := e.tabs(); n >= 1 && n <= len(ts) {
			return m, e.goTab(ts[n-1]), true
		}
		return m, nil, true
	}
	return m, nil, false
}

// entryRigKey handles the keys of live logging: toggling it, resetting
// the time on and syncing the form with the rig.
func (m Model) entryRigKey(msg tea.KeyPressMsg) (Model, tea.Cmd, bool) {
	k, e := m.entryKeys, &m.entry
	switch {
	case key.Matches(msg, k.Live):
		// An edited QSO stays in post mode, so the rig never changes it.
		if !e.editing {
			next, cmd := m.toggleLive()
			return next, cmd, true
		}
	case key.Matches(msg, k.ResetTime):
		if e.live {
			e.setOn(m.now())
			m.revalidateEntry()
		}
	case key.Matches(msg, k.SyncRig):
		if e.live {
			e.hand = [qsoentry.FieldCount]bool{}
			if m.rigState.haveState {
				m.applyRigState(m.rigState.state)
			}
		}
	default:
		return m, nil, false
	}
	return m, nil, true
}

// entryFieldKey handles a key press in the focused field: opening the
// editor or the list of options, moving between fields or editing the
// field.
func (m Model) entryFieldKey(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	k, e := m.entryKeys, &m.entry
	switch {
	case key.Matches(msg, k.Editor) && slices.Contains(entryEditorFields, e.focus):
		return m.openEditor()
	case isPicked(e.focus) && !e.readOnly(e.focus) && key.Matches(msg, k.List) &&
		(msg.String() != "space" || e.picker(e.focus).typed == ""):
		// A space after typing is part of a code, such as VARA HF.
		e.openList()
		return m, nil
	case isMultiLine(e.focus) && key.Matches(msg, e.area(e.focus).KeyMap.InsertNewline):
		// Enter starts a new line of a multi-line field rather than moving
		// on.
		return m.editEntry(msg)
	case key.Matches(msg, k.NextField):
		return m, e.focusField(e.stepFocus(1))
	case key.Matches(msg, k.PrevField):
		return m, e.focusField(e.stepFocus(-1))
	}
	return m.editEntry(msg)
}

// openList opens the list of the focused picker's options, below the most
// used modes for the mode.
func (e *entry) openList() {
	var common []adif.Enum
	if e.focus == qsoentry.Mode {
		common = adif.CommonModes()
	}
	p := e.picker(e.focus)
	e.list = newPickList(common, p.options, p.value())
}

// updateList sends a key press to the open list, then fills in what
// follows from the item picked, if any.
func (m Model) updateList(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	e := &m.entry
	it, ok := e.list.update(msg)
	if !ok {
		return m, nil
	}
	before := e.form()
	e.pick(it)
	return m, m.followEdit(e.focus, before)
}

// pick chooses the list item it in the focused picker: the option it was,
// so of two stations with one name the one picked, or else, as when the
// rig changed the options while the list was open, the option with its
// code. A common mode none of the modes is a submode, such as FT4, which
// picks its mode and then it.
func (e *entry) pick(it pickItem) {
	p := e.picker(e.focus)
	old := p.i
	switch {
	case it.i >= 0 && it.i < len(p.options) && p.options[it.i].Code == it.Code:
		p.i, p.typed = it.i, ""
	case e.focus == qsoentry.Mode && !strings.EqualFold(adif.ModeOf(it.Code), it.Code):
		p.set(adif.ModeOf(it.Code))
		e.picker(qsoentry.Submode).setOptions(e.submodes())
		e.picker(qsoentry.Submode).set(it.Code)
	default:
		p.set(it.Code)
	}
	if p.i != old && e.focus == qsoentry.StationName {
		e.fillStation()
	}
}

// editEntry sends msg, a key press or other input such as a paste, to the
// field with focus, then fills in what follows from the change.
func (m Model) editEntry(msg tea.Msg) (Model, tea.Cmd) {
	e := &m.entry
	if e.saving || e.readOnly(e.focus) {
		return m, nil
	}
	before := e.form()
	var cmd tea.Cmd
	switch {
	case isPicked(e.focus):
		k, ok := msg.(tea.KeyPressMsg)
		if ok && e.picker(e.focus).update(k) && e.focus == qsoentry.StationName {
			e.fillStation()
		}
	case isMultiLine(e.focus):
		*e.area(e.focus), cmd = e.area(e.focus).Update(msg)
	default:
		in := e.input(e.focus)
		if k, ok := msg.(tea.KeyPressMsg); ok && key.Matches(k, in.KeyMap.AcceptSuggestion) && in.CurrentSuggestion() != "" {
			// The suggestion replaces what was typed, so a tag keeps the
			// logbook's spelling.
			in.SetValue(in.CurrentSuggestion())
			in.CursorEnd()
			break
		}
		*in, cmd = in.Update(msg)
	}
	return m, tea.Batch(cmd, m.followEdit(e.focus, before))
}

// followEdit fills in what follows from a change by hand to field f, from
// the form before, if the form changed, and returns the command that keeps
// the tab shown.
func (m *Model) followEdit(f qsoentry.Field, before qsoentry.Form) tea.Cmd {
	e := &m.entry
	after := e.form()
	if after == before {
		return nil
	}
	e.markHand(f)
	e.fillIn(before, after)
	e.followCall(before, after, m.now())
	cmd := e.keepTab()
	m.revalidateEntry()
	return cmd
}

// openEditor opens the field with focus in the user's editor, suspending
// the screen until it exits. A failure to start it is shown on the status
// line.
func (m Model) openEditor() (Model, tea.Cmd) {
	e := &m.entry
	argv, err := editor.Command(m.getenv)
	if err != nil {
		e.err = fmt.Errorf("open editor: %w", err)
		return m, nil
	}
	f := e.focus
	cmd, path, err := editor.Prepare(argv, e.value(f))
	if err != nil {
		e.err = fmt.Errorf("open editor: %w", err)
		return m, nil
	}
	gen := e.gen
	return m, tea.ExecProcess(cmd, func(err error) tea.Msg {
		return entryEditedMsg{gen: gen, field: f, path: path, err: err}
	})
}

// applyEdited puts the text left by the editor in its field, flattened to
// one line for the comment, then fills in what follows as for a change by
// hand. The file is always removed. An editor that failed keeps the old
// value and shows its error; an edit for a closed screen, or an earlier
// opening, is dropped, though a failure to read or remove its file still
// shows on whichever screen is open.
func (m Model) applyEdited(msg entryEditedMsg) (Model, tea.Cmd) {
	e := &m.entry
	text, readErr := editor.ReadBack(msg.path)
	if !e.open || msg.gen != e.gen {
		if readErr != nil {
			err := fmt.Errorf("edit %s: %w", entryLabels[msg.field], readErr)
			if e.open {
				e.err = err
			} else {
				m.idx.msg = err.Error()
			}
		}
		return m, nil
	}
	if err := errors.Join(msg.err, readErr); err != nil {
		e.err = fmt.Errorf("edit %s: %w", entryLabels[msg.field], err)
		return m, nil
	}
	if isMultiLine(msg.field) {
		text = editor.MultiLine(text)
	} else {
		text = editor.SingleLine(text)
	}
	before := e.form()
	e.setValue(msg.field, text)
	if !isMultiLine(msg.field) {
		e.input(msg.field).CursorEnd()
	}
	return m, m.followEdit(msg.field, before)
}

// fillIn fills in what follows from a change to the form from before to
// after: the submodes and default reports from the mode, the bands from the
// freqs, the DXCC entity, continent and zones from the call and the tag
// completions from the tags. A data mode is kept for a rig in a packet mode.
func (e *entry) fillIn(before, after qsoentry.Form) {
	changed := func(f qsoentry.Field) bool { return after[f] != before[f] }
	if changed(qsoentry.Mode) {
		e.picker(qsoentry.Submode).setOptions(e.submodes())
	}
	if changed(qsoentry.Mode) || changed(qsoentry.Submode) {
		e.fillRST()
		if mode := e.value(qsoentry.Mode); qsoentry.IsDataMode(mode) {
			e.dataMode, e.dataSubmode = mode, e.value(qsoentry.Submode)
		}
	}
	if changed(qsoentry.Freq) {
		e.band = e.fillBand(qsoentry.Freq, qsoentry.Band, e.band)
	}
	if changed(qsoentry.FreqRX) {
		e.bandRX = e.fillBand(qsoentry.FreqRX, qsoentry.BandRX, e.bandRX)
	}
	if changed(qsoentry.Call) {
		e.fillDXCC()
	}
	if changed(qsoentry.Tags) {
		e.setTagSuggestions()
	}
}

// fillRST fills in the default report for the mode and submode, in each
// report field that is empty or holds the last default.
func (e *entry) fillRST() {
	rst := qsoentry.DefaultRST(e.value(qsoentry.Mode), e.value(qsoentry.Submode))
	for _, f := range []qsoentry.Field{qsoentry.RSTSent, qsoentry.RSTRcvd} {
		if v := e.input(f).Value(); v == "" || v == e.rst {
			e.input(f).SetValue(rst)
		}
	}
	e.rst = rst
}

// fillBand fills in the band of the freq in freq, in the band field if it
// is empty or holds last, the band last filled in. It returns the band
// filled in.
func (e *entry) fillBand(freq, band qsoentry.Field, last string) string {
	derived := freqBand(e.input(freq).Value())
	if v := e.input(band).Value(); v == "" || v == last {
		e.input(band).SetValue(derived)
	}
	return derived
}

// validateEntry checks the form, keeping its errors for the view.
func (m *Model) validateEntry() {
	_, err := qsoentry.Build(m.entry.withOff(m.entry.form()), m.now())
	m.entry.errs, _ = errors.AsType[qsoentry.Errors](err)
}

// revalidateEntry checks the form again after it changes, if the last save
// failed validation, so the errors shown stay up to date.
func (m *Model) revalidateEntry() {
	if m.entry.errs != nil {
		m.validateEntry()
	}
}
