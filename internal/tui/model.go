// Package tui contains the Bubble Tea models that make up the jstlogger UI.
package tui

import (
	"context"
	"os"
	"strings"
	"time"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jstewart/jstlogger/internal/callbook"
	"github.com/jstewart/jstlogger/internal/callsign"
	"github.com/jstewart/jstlogger/internal/logbook"
	"github.com/jstewart/jstlogger/internal/qsoentry"
	"github.com/jstewart/jstlogger/internal/rig"
)

// Model is the root model. It owns the screen layout (header, body, footer)
// and global keybindings; the QSO index fills the body.
type Model struct {
	// ctx is the program's context, which the commands the model returns
	// derive theirs from, so quitting the program cancels them.
	ctx context.Context

	keys       keyMap
	indexKeys  indexKeyMap
	pagerKeys  pagerKeyMap
	promptKeys promptKeyMap
	entryKeys  entryKeyMap
	help       help.Model
	styles     styles
	// fixedBackground reports whether WithBackground fixed the styles for
	// a dark or a light background. Otherwise the terminal is asked, and
	// the styles are for a dark one until it answers.
	fixedBackground bool
	// colorless reports whether the terminal shows no colors, such as
	// under NO_COLOR, which the styles make up for.
	colorless bool
	// helpModal lists the keybindings in effect, over the body, while open.
	helpModal helpModal

	// rig is nil when no rig is configured.
	rig      RigController
	rigName  string
	rigState rigState
	// rigErr is the error from the last rig command, shown until the next
	// successful command or key press.
	rigErr error
	// rigModal sets the rig's frequency, mode and passband, over the body,
	// while open.
	rigModal rigModal
	// rigGen numbers the changes the rig modal sends to the rig, so the
	// result of one the modal no longer waits for is told apart.
	rigGen int
	// freqs is the history of the frequencies set in the rig modal, and
	// recentModes the modes, most recent first. Neither outlives the
	// session.
	freqs       history
	recentModes []string

	// openURL opens a URL in the browser; nil disables the pager's lookup
	// keys.
	openURL func(ctx context.Context, url string) error
	// lookupErr is the error from the last lookup, shown until the next
	// successful lookup or key press.
	lookupErr error

	// lotw looks up the LoTW use of the pager QSO and of the index rows
	// a %L column shows; nil shows none.
	lotw LoTWLookup
	// lotwErr is the error from the last LoTW sync or lookup, shown
	// until the next successful sync or key press.
	lotwErr error

	// dxcc looks up the DXCC entity of the call typed into the New QSO
	// screen; nil fills in and shows none.
	dxcc DXCCLookup

	// callbook looks up the details of the call typed into the New QSO
	// screen, and of the marked QSOs on ;c; nil fills them in from the
	// logbook alone, and disables ;c.
	callbook callbook.Looker
	// sync is the running sync of the marked QSOs with the callbook, or nil
	// when none runs, and syncGen numbers the runs.
	sync    *callbookSync
	syncGen int

	// lotwSyncer syncs QSOs with LoTW on W and ;w; nil disables both.
	lotwSyncer LoTWSyncer
	// lotwSync is the running sync with LoTW, or nil when none runs, and
	// lotwSyncGen numbers the runs.
	lotwSync    *lotwSyncRun
	lotwSyncGen int

	// eqsl looks up the pager QSO's eQSL AG membership; nil shows none.
	eqsl EQSLLookup
	// eqslErr is the error from the last eQSL sync or pager lookup, shown
	// until the next successful sync or key press.
	eqslErr error

	// now returns the current time.
	now func() time.Time
	// tick is tea.Tick, which the tests replace to send the ticks
	// themselves.
	tick func(d time.Duration, fn func(time.Time) tea.Msg) tea.Cmd
	// getenv is os.Getenv, which the tests replace to pick the editor.
	getenv func(string) string

	// logbook is nil when no logbook is open.
	logbook logbook.Store
	idx     index
	// pager is shown in the body, below a strip of the index, while open.
	pager pager
	// entry is the New QSO screen, shown in the body in place of the index
	// while open.
	entry entry
	// fle is the dialog, drawn over the body while open, that shows the
	// QSOs entered as Fast Log Entry text. fleSaving is true while those
	// QSOs are being saved.
	fle       fleDialog
	fleSaving bool
	// stations are the station profiles the New QSO screen picks our side
	// of each QSO from, the first by default.
	stations []qsoentry.Station

	// markedFuncs are the index functions that accept the mark-prefix. The
	// bulk operations register here.
	markedFuncs []markedFunc

	prompt    promptKind
	input     textinput.Model
	promptErr error
	// confirm is the y/N question open while prompt is promptConfirm.
	confirm *pendingConfirm
	// patterns is the history shared by the pattern prompts.
	patterns history

	// version is the program version written to exported files.
	version string

	width  int
	height int
}

// New returns the root model configured by opts. The commands it returns
// run under ctx, the program's context, and stop when it is cancelled.
func New(ctx context.Context, opts ...Option) Model {
	m := Model{
		ctx:        ctx,
		promptKeys: defaultPromptKeys(),
		entryKeys:  defaultEntryKeys(),
		help:       help.New(),
		styles:     defaultStyles(true),
		input:      newInput(true),
		idx:        newIndex(),
		pager:      pager{indexLines: defaultPagerIndexLines, configLines: defaultPagerIndexLines},
		entry:      newEntry(true),
		now:        time.Now,
		tick:       tea.Tick,
		getenv:     os.Getenv,
	}
	m.help.Styles = m.styles.footerHelp()
	for _, opt := range opts {
		opt(&m)
	}
	m.idx.lotw.now = m.now
	m.keys = defaultKeys(m.rig != nil)
	m.indexKeys = defaultIndexKeys(m.logbook != nil)
	if m.callbook == nil {
		// Copied into the pager's keys below, so neither help lists it.
		m.indexKeys.BulkSync.SetEnabled(false)
	}
	if m.lotwSyncer == nil {
		m.indexKeys.SyncLoTW.SetEnabled(false)
		m.indexKeys.BulkSyncLoTW.SetEnabled(false)
	}
	m.pagerKeys = defaultPagerKeys(m.openURL != nil, m.indexKeys)
	if m.logbook != nil {
		m.markedFuncs = m.bulkFuncs()
	}
	return m
}

// WithVersion sets the program version written to exported files.
func WithVersion(v string) Option {
	return func(m *Model) {
		m.version = v
	}
}

// Init asks the terminal for its background color, unless WithBackground
// fixed it, and loads the QSO index when a logbook is open.
func (m Model) Init() tea.Cmd {
	var cmds []tea.Cmd
	if !m.fixedBackground {
		cmds = append(cmds, tea.RequestBackgroundColor)
	}
	if m.logbook != nil {
		cmds = append(cmds, loadIndexCmd(m.ctx, m.logbook, m.idx.gen, m.idx.limit.expr, m.idx.sort, 0, 0, m.idx.wantsTags()))
	}
	return tea.Batch(cmds...)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	m, cmd := m.update(msg)
	return m, tea.Batch(cmd, m.layout())
}

// updateKey sends a key press to what has the keyboard, in order: the
// help modal, the rig modal, the FLE dialog, the open prompt, the New QSO
// screen, the mark-prefix, the lookup-prefix, the running syncs' stop key,
// then the global keys, the pager and the index.
func (m Model) updateKey(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	if m.helpModal.open {
		return m.updateHelp(msg)
	}
	if m.rigModal.open {
		return m.updateRigModal(msg)
	}
	if m.fle.open {
		return m.updateFLE(msg)
	}
	if m.promptOpen() {
		return m.updatePrompt(msg)
	}
	m.rigErr = nil
	m.lookupErr = nil
	m.lotwErr = nil
	m.eqslErr = nil
	m.idx.msg = ""
	if m.entry.open {
		return m.updateEntry(msg)
	}
	if m.idx.prefix {
		return m.updatePrefix(msg)
	}
	// The lookup-prefix comes before the global keys, so gq opens QRZ
	// rather than closing the pager.
	if m.pager.lookupPrefix {
		return m.updateLookup(msg)
	}
	// esc stops the running syncs before it closes the pager.
	if (m.sync != nil || m.lotwSync != nil) && key.Matches(msg, syncStop) {
		if m.sync != nil {
			m = m.stopSync()
		}
		if m.lotwSync != nil {
			m = m.stopLoTWSync()
		}
		return m, nil
	}
	return m.updateGlobalKey(msg)
}

// updateGlobalKey handles the keys that work on both the index and the
// pager, and sends any other key to whichever of them is shown.
func (m Model) updateGlobalKey(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	keys := m.globalKeys()
	switch {
	case m.fleSaving && msg.String() == "q" && key.Matches(msg, keys.Quit):
		// Quitting would drop the QSOs entered as FLE before they are
		// stored; ctrl+c still quits.
		m.idx.msg = msgFLESaving
		return m, nil
	case m.lotwSync != nil && msg.String() == "q" && key.Matches(msg, keys.Quit):
		// Quitting would stop an upload midway; ctrl+c still quits.
		m.idx.msg = msgLoTWSyncQuit
		return m, nil
	case key.Matches(msg, keys.Quit):
		if m.lotwSync != nil {
			m.lotwSync.cancel()
		}
		return m, tea.Quit
	case key.Matches(msg, keys.Help):
		return m.openHelp(), nil
	case key.Matches(msg, keys.Rig):
		return m.openRigModal()
	case m.pager.open:
		return m.updatePager(msg)
	default:
		return m.updateIndex(msg)
	}
}

func (m Model) update(msg tea.Msg) (Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		m.help.SetWidth(msg.Width)
		m.sizeInput()

	case tea.KeyPressMsg:
		return m.updateKey(msg)

	case tea.MouseClickMsg:
		return m.click(msg.Mouse())

	case tea.MouseWheelMsg:
		return m.wheel(msg.Mouse()), nil

	case tea.MouseMsg:
		// Releases and drags do nothing, and are no input for the open
		// prompt or the New QSO screen's fields.

	case indexLoadedMsg:
		stale := m.idx.settle(msg.gen)
		before, _ := m.idx.current()
		var cmd tea.Cmd
		if m.idx.applyLoad(msg) {
			// A reload after a delete can leave the cursor's row on
			// another QSO, which starts at the top, as after j.
			if after, _ := m.idx.current(); m.pager.open && after.ID != before.ID {
				m.pager.scroll = 0
			}
			cmd = m.lookupIndexLoTW(msg.rows)
		}
		return m.refreshStale(stale, cmd)

	case indexBlockMsg:
		if m.idx.applyBlock(msg) {
			return m, m.lookupIndexLoTW(msg.rows)
		}

	case indexLimitMsg:
		stale := m.idx.settle(msg.gen)
		var cmd tea.Cmd
		if m.idx.applyLimit(msg) {
			cmd = m.lookupIndexLoTW(msg.rows)
		}
		return m.refreshStale(stale, cmd)

	case indexMarksMsg:
		m.idx.applyMarks(msg)

	case indexSearchMsg:
		m.idx.applySearch(msg)

	case indexBulkMsg:
		return m.applyBulk(msg)

	case callbookSyncStepMsg:
		return m.applySyncStep(msg)

	case lotwSyncAskMsg:
		return m.applyLoTWSyncAsk(msg)

	case lotwSyncProgressMsg:
		return m.applyLoTWProgress(msg)

	case lotwSyncDoneMsg:
		return m.applyLoTWSyncDone(msg)

	case entryTagsMsg:
		m.entry.applyTags(msg)

	case entrySavedMsg:
		return m.applySaved(msg)

	case editLoadedMsg:
		return m.applyEditLoaded(msg)

	case entryTickMsg:
		return m.tickEntry(msg)

	case entryEditedMsg:
		return m.applyEdited(msg)

	case fleEditedMsg:
		return m.applyFLEEdited(msg)

	case fleSavedMsg:
		return m.applyFLESaved(msg)

	case entryWorkedTickMsg:
		return m, m.tickWorked(msg)

	case entryWorkedMsg:
		m.entry.applyWorked(msg)

	case entryCallbookTickMsg:
		return m.tickCallbook(msg)

	case entryCallbookMsg:
		m.applyCallbook(msg)

	case pagerQSOMsg:
		q, _ := m.idx.current()
		m.pager.applyQSO(msg, q.ID)

	case lotwLookupMsg:
		q, _ := m.idx.current()
		if m.pager.applyLoTW(msg, callsign.Base(q.Call)) && msg.err != nil {
			m.lotwErr = msg.err
		}

	case entryLoTWMsg:
		m.applyEntryLoTW(msg)

	case lotwUsersMsg:
		if err := m.idx.lotw.apply(msg); err != nil {
			m.lotwErr = err
		}

	case LoTWSynced:
		return m, m.applyLoTWSynced(msg)

	case LogbookChanged:
		return m.refreshIndex()

	case eqslLookupMsg:
		q, _ := m.idx.current()
		if m.pager.applyEQSL(msg, callsign.Base(q.Call)) && msg.err != nil {
			m.eqslErr = msg.err
		}

	case EQSLSynced:
		m.applyEQSLSynced(msg)

	case rig.StateChanged:
		m.rigState.state = msg.State
		m.rigState.haveState = true
		m.applyRigState(msg.State)

	case tea.BackgroundColorMsg:
		if !m.fixedBackground {
			m = m.setBackground(msg.IsDark())
		}

	case tea.ColorProfileMsg:
		m = m.setColorProfile(msg.Profile)

	case rig.ConnectionChanged:
		m.rigState.conn = msg
		switch msg.Status {
		case rig.Connected:
			m.rigState.downErr = nil
		case rig.Disconnected:
			m.rigState.downErr = msg.Err
		}

	case rigResultMsg:
		return m.applyRigResult(msg), nil

	case lookupResultMsg:
		m.lookupErr = msg.err

	default:
		// A paste filters the open help modal, and the screen behind gets
		// none.
		if paste, ok := msg.(tea.PasteMsg); ok && m.helpModal.open {
			return m, m.helpModal.paste(paste)
		}
		// Other input, such as pastes, goes to the rig modal's focused
		// field.
		if m.rigModal.open {
			return m, m.rigModal.input(msg)
		}
		// Other input, such as pastes, goes to the open prompt, but not to
		// a y/N question or the sort prompt, or else to the New QSO screen.
		if m.promptOpen() && !isKeyPrompt(m.prompt) {
			var cmd tea.Cmd
			m.input, cmd = m.input.Update(msg)
			return m, cmd
		}
		if m.entry.open && !m.promptOpen() {
			return m.editEntry(msg)
		}
	}

	return m, nil
}

func (m Model) View() tea.View {
	header := m.headerView()
	footer := m.footerView()

	bodyHeight := m.bodyHeight()
	content := m.styles.muted.Render("No QSOs yet.")
	switch {
	case m.logbook != nil && m.entry.open:
		content = m.entryView(m.bodyWidth(), bodyHeight)
	case m.logbook != nil && m.pager.open:
		content = m.pagerView(m.bodyWidth(), bodyHeight)
	case m.logbook != nil:
		content = m.idx.view(m.styles, m.bodyWidth(), bodyHeight, m.prompt == promptJump)
	}
	// The help modal opens over the rig modal and the FLE dialog.
	if m.rigModal.open {
		content = overlay(content, m.rigModalView(m.bodyWidth(), bodyHeight), m.bodyWidth(), bodyHeight)
	}
	if m.fle.open {
		content = overlay(content, m.fleView(m.bodyWidth(), bodyHeight), m.bodyWidth(), bodyHeight)
	}
	if m.helpModal.open {
		content = m.overlayHelp(content, m.bodyWidth(), bodyHeight)
	}
	body := m.styles.body.
		Width(m.width).
		Height(bodyHeight).
		Render(content)

	v := tea.NewView(lipgloss.JoinVertical(lipgloss.Left, header, body, footer))
	v.AltScreen = true
	v.MouseMode = m.mouseMode()
	return v
}

// headerView renders the title badge and, when a rig is configured, the rig
// status right-aligned, truncated to the terminal width.
func (m Model) headerView() string {
	title := m.styles.titleBadge.Render(" jstlogger ")
	if m.rig == nil {
		return m.styles.header.MaxWidth(m.width).Render(title)
	}

	status := m.rigStatusView()
	inner := m.width - m.styles.header.GetHorizontalFrameSize()
	gap := max(inner-lipgloss.Width(title)-lipgloss.Width(status), 1)
	return m.styles.header.
		MaxWidth(m.width).
		Render(title + strings.Repeat(" ", gap) + status)
}

// footerView renders the short help of the keys in effect, or of the open
// help modal, preceded by the open prompt or the last rig command, lookup,
// LoTW sync or eQSL sync error.
func (m Model) footerView() string {
	var lines []string
	var keys help.KeyMap = m.contextKeys()
	if m.helpModal.open {
		keys = m.helpModal.keys()
	}
	switch {
	case m.promptOpen():
		lines = append(lines, m.promptView())
	case m.rigErr != nil:
		lines = append(lines, m.styles.err.Render(m.rigErr.Error()))
	case m.lookupErr != nil:
		lines = append(lines, m.styles.err.Render(m.lookupErr.Error()))
	default:
		// Both background syncs can fail at once, as when offline, so
		// neither error hides the other.
		for _, err := range []error{m.lotwErr, m.eqslErr} {
			if err != nil {
				lines = append(lines, m.styles.err.Render(err.Error()))
			}
		}
	}
	lines = append(lines, m.help.View(keys))
	return m.styles.footer.
		MaxWidth(m.width).
		Render(lipgloss.JoinVertical(lipgloss.Left, lines...))
}

// bodyHeight is the height of the body, between the header and footer.
func (m Model) bodyHeight() int {
	return max(m.height-lipgloss.Height(m.headerView())-lipgloss.Height(m.footerView()), 0)
}

// bodyWidth is the width inside the body's padding.
func (m Model) bodyWidth() int {
	return max(m.width-m.styles.body.GetHorizontalFrameSize(), 0)
}

// layout fits the index to the space between the header and footer, which
// change height with the prompt and help, or to the strip above the open
// pager, and returns a command loading any rows that come into view and
// the whole QSO the pager shows, and its LoTW use and eQSL AG membership,
// and the LoTW use, earlier QSOs and callbook details of the call typed
// into the New QSO screen.
func (m *Model) layout() tea.Cmd {
	// A reload or bulk delete may have left no QSO for the pager to show.
	if m.idx.total == 0 && m.pager.open {
		*m = m.closePager()
	}
	bodyHeight := m.height - lipgloss.Height(m.headerView()) - lipgloss.Height(m.footerView())
	if m.pager.open {
		m.idx.setHeight(pagerStripHeight(m.pager.indexLines, bodyHeight))
		// A taller pager, after a resize or in a taller window, has less
		// of the tab left to scroll.
		m.pager.scroll = min(m.pager.scroll, m.pagerBottom())
	} else {
		m.idx.setHeight(bodyHeight - indexChrome)
	}
	m.sizeEntryAreas(bodyHeight)
	if m.logbook == nil {
		return nil
	}
	var cmds []tea.Cmd
	for _, b := range m.idx.missing() {
		cmds = append(cmds, loadBlockCmd(m.ctx, m.logbook, m.idx.gen, m.idx.limit.expr, m.idx.sort, b, m.idx.wantsTags()))
	}
	return tea.Batch(append(cmds, m.fetch(), m.fetchLoTW(), m.fetchEQSL(), m.fetchEntryLoTW(), m.fetchWorked(), m.fetchCallbook())...)
}

// indexMotion is a key of the QSO index that only moves the cursor or the
// view.
type indexMotion struct {
	binding key.Binding
	move    func(*index)
}

// motions returns the cursor and view motions of k, in the order the index
// tries them.
func (k indexKeyMap) motions() []indexMotion {
	return []indexMotion{
		{k.Next, (*index).next},
		{k.Prev, (*index).prev},
		{k.NextPage, (*index).nextPage},
		{k.PrevPage, (*index).prevPage},
		{k.HalfDown, (*index).halfDown},
		{k.HalfUp, (*index).halfUp},
		{k.NextLine, (*index).nextLine},
		{k.PrevLine, (*index).prevLine},
		{k.TopPage, (*index).topPage},
		{k.MiddlePage, (*index).middlePage},
		{k.BottomPage, (*index).bottomPage},
		{k.First, (*index).first},
		{k.Last, (*index).last},
	}
}

// updateIndex handles a key press on the QSO index. The motions come
// first, then the keys that open something or act on the QSOs.
func (m Model) updateIndex(msg tea.KeyPressMsg) (Model, tea.Cmd) {
	k, x := m.indexKeys, &m.idx
	for _, mv := range k.motions() {
		if key.Matches(msg, mv.binding) {
			mv.move(x)
			return m, nil
		}
	}
	switch {
	case key.Matches(msg, k.Open):
		return m.openPager(), nil
	case key.Matches(msg, k.NewQSO):
		return m.openEntry()
	case key.Matches(msg, k.FLE):
		return m.startFLE()
	case key.Matches(msg, k.Edit):
		return m, m.editCurrent()
	case key.Matches(msg, k.Mark):
		x.toggleMark()
	case key.Matches(msg, k.Jump):
		next, cmd := m.openPrompt(promptJump)
		next.input.SetValue(msg.String())
		next.input.CursorEnd()
		return next, cmd
	case key.Matches(msg, k.Limit):
		return m.openPrompt(promptLimit)
	case key.Matches(msg, k.Sort):
		return m.askSort(false), nil
	case key.Matches(msg, k.SortReverse):
		return m.askSort(true), nil
	case key.Matches(msg, k.MarkPattern):
		return m.openPrompt(promptMark)
	case key.Matches(msg, k.UnmarkPattern):
		return m.openPrompt(promptUnmark)
	case key.Matches(msg, k.Reload):
		return m.reloadIndex()
	case key.Matches(msg, k.Search, k.SearchReverse, k.SearchNext, k.SearchOpposite) && !x.loaded:
		// There is nothing to search until the index loads.
	case key.Matches(msg, k.Search):
		return m.openPrompt(promptSearch)
	case key.Matches(msg, k.SearchReverse):
		return m.openPrompt(promptSearchReverse)
	case key.Matches(msg, k.SearchNext):
		return m, m.searchAgain(false)
	case key.Matches(msg, k.SearchOpposite):
		return m, m.searchAgain(true)
	case key.Matches(msg, k.Delete):
		return m.askDeleteCurrent(), nil
	case key.Matches(msg, k.SyncLoTW):
		return m.askLoTWSync(nil)
	case key.Matches(msg, k.MarkPrefix) && x.loaded:
		x.armPrefix()
	}
	return m, nil
}

// reloadIndex clears and redraws the screen, and reloads the QSO count and
// rows under the current limit, keeping the cursor on the same QSO when it
// still matches. Loads already under way, including a new limit, are
// dropped. The redraw repairs a screen the terminal has drawn wrong.
func (m Model) reloadIndex() (Model, tea.Cmd) {
	id := m.idx.restart()
	return m, tea.Batch(tea.ClearScreen, loadIndexCmd(m.ctx, m.logbook, m.idx.gen, m.idx.limit.expr, m.idx.sort, id, m.idx.cursor, m.idx.wantsTags()))
}
