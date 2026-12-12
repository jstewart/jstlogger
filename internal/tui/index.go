package tui

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jstewart/jstlogger/internal/indexfmt"
	"github.com/jstewart/jstlogger/internal/logbook"
	"github.com/jstewart/jstlogger/internal/pattern"
)

const (
	// indexBlockSize is how many rows the index loads at a time: the most
	// one logbook query returns, so a block is never cut short.
	indexBlockSize = logbook.MaxPageSize
	// indexPrefetch is how many rows beyond the visible ones are kept
	// loaded, so the next block arrives before the cursor reaches it.
	indexPrefetch = 100
	// indexMaxBlocks bounds the block cache. The blocks farthest from the
	// cursor are dropped first.
	indexMaxBlocks = 8
	// logbookTimeout bounds each logbook query the index runs.
	logbookTimeout = 5 * time.Second
)

// Messages shown on the index status line.
const (
	msgLastQSO          = "You are on the last QSO."
	msgFirstQSO         = "You are on the first QSO."
	msgLastPage         = "You are on the last page."
	msgFirstPage        = "You are on the first page."
	msgScrollDownEnd    = "You can't scroll down farther."
	msgScrollUpEnd      = "You can't scroll up farther."
	msgNoMatch          = "No QSOs match the pattern."
	msgNoSearch         = "No search pattern."
	msgNotFound         = "Not found."
	msgSearchWrapTop    = "Search wrapped to top."
	msgSearchWrapBottom = "Search wrapped to bottom."
	msgNoMarks          = "No marked QSOs."
)

// index is the scrolling list of QSOs, in the order of its sort, newest
// first unless the sort is changed. Rows are identified by their position
// in that order; row 0 is the first QSO. Only the rows near the view are
// cached, in blocks of indexBlockSize, so the logbook can be any size.
type index struct {
	// loaded reports whether total is known.
	loaded bool
	total  int
	// cursor is the selected row and top the first visible row.
	cursor int
	top    int
	// height is the number of rows visible.
	height int

	// blocks caches rows by block number: block b holds rows
	// b*indexBlockSize onward.
	blocks map[int][]logbook.QSO
	// pending holds the blocks being loaded, and blocks that failed to
	// load, which are not retried until the next reload.
	pending map[int]bool
	// gen counts reloads; results of a load started before the latest
	// reload are dropped.
	gen int
	// settling reports that a load under a new limit or sort is under
	// way. A background change to the logbook waits for it, marking the
	// index stale, rather than restarting: restarting would drop the new
	// limit, or lose the cursor's QSO, whose row a new sort drops.
	settling bool
	// stale reports that the logbook changed while settling, so the index
	// reloads once the load lands.
	stale bool

	// limit restricts the rows to the QSOs matching a pattern; the zero
	// limit shows every QSO.
	limit indexLimit
	// sort orders the rows, logbook.DefaultSort unless changed.
	sort logbook.Sort

	// marks holds the IDs of the marked QSOs. Limiting the index does not
	// change them.
	marks map[int64]bool

	// search is the last search, which n and N repeat. Limiting or
	// reloading the index does not clear it.
	search indexSearch

	// prefix reports whether the mark-prefix is armed: the next key runs its
	// function on every marked QSO instead of the one under the cursor.
	prefix bool

	// format lays out the header and rows, and unit is the unit of its
	// distances.
	format indexfmt.Format
	unit   indexfmt.Unit

	// lotw caches the LoTW use of the rows' callsigns, which a %L column
	// shows.
	lotw indexLoTW

	// progress is the progress of a long operation, such as a sync of the
	// marked QSOs with the callbook, shown on the status line until it
	// finishes, key presses or not.
	progress string
	// msg is shown on the status line until the next key press.
	msg string
	// err is the last load error, shown until a reload succeeds.
	err error
}

// defaultIndexFormat is indexfmt.Default parsed: the index's layout unless
// WithIndexFormat sets another.
var defaultIndexFormat = func() indexfmt.Format {
	f, err := indexfmt.Parse(indexfmt.Default)
	if err != nil {
		panic(fmt.Sprintf("parse default index format: %v", err))
	}
	return f
}()

func newIndex() index {
	return index{
		blocks:  map[int][]logbook.QSO{},
		pending: map[int]bool{},
		marks:   map[int64]bool{},
		sort:    logbook.DefaultSort,
		format:  defaultIndexFormat,
		unit:    indexfmt.Mi,
		lotw:    newIndexLoTW(),
	}
}

// WithIndexFormat lays out the index's header and rows by f, showing
// distances in unit.
func WithIndexFormat(f indexfmt.Format, unit indexfmt.Unit) Option {
	return func(m *Model) {
		m.idx.format = f
		m.idx.unit = unit
	}
}

// indexLimit is a limit on the QSOs the index shows: the pattern as typed
// and the expression it parses to. The zero indexLimit, with a nil expr,
// shows every QSO.
type indexLimit struct {
	expr logbook.Expr
	text string
}

// indexSearch is a search of the index: the pattern as typed, the
// expression it parses to and the direction it was typed in. The zero
// indexSearch, with a nil expr, means no search has been made.
type indexSearch struct {
	expr     logbook.Expr
	text     string
	backward bool
}

// indexLoadedMsg reports a full (re)load: the row count and the block
// holding the cursor.
type indexLoadedMsg struct {
	gen    int
	total  int
	cursor int
	block  int
	rows   []logbook.QSO
	err    error
	// keepTop leaves the view's first row where it was, rather than moving
	// it with the cursor, so QSOs added above the cursor show up.
	keepTop bool
}

// indexBlockMsg reports one loaded block.
type indexBlockMsg struct {
	gen   int
	block int
	rows  []logbook.QSO
	err   error
}

// indexLimitMsg reports a load under a new limit, which the index adopts
// only if some QSOs match it.
type indexLimitMsg struct {
	indexLoadedMsg
	limit indexLimit
}

// indexMarksMsg reports the IDs of the QSOs a pattern matched, to mark when
// add is true and to unmark otherwise.
type indexMarksMsg struct {
	ids []int64
	add bool
	err error
}

// indexSearchMsg reports the row a search found, and whether it wrapped
// past the end of the index to find it. An err wrapping logbook.ErrNotFound
// means no QSO matched, even after wrapping.
type indexSearchMsg struct {
	gen      int
	row      int
	wrapped  bool
	backward bool
	err      error
}

// loadIndexCmd returns a command that counts the QSOs matching limit and
// loads the block holding the cursor, in the order of sort. The cursor goes
// to the QSO with the given ID if it still matches, and otherwise to row
// fallback. A nil limit matches every QSO. When tags is true the rows carry
// their tags.
func loadIndexCmd(ctx context.Context, s logbook.Store, gen int, limit logbook.Expr, sort logbook.Sort, id int64, fallback int, tags bool) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, logbookTimeout)
		defer cancel()
		msg := indexLoadedMsg{gen: gen}
		msg.err = func() error {
			total, err := s.Count(ctx, limit)
			if err != nil {
				return fmt.Errorf("load index: %w", err)
			}
			cursor := fallback
			if id != 0 {
				n, err := s.IndexOf(ctx, limit, sort, id)
				switch {
				case err == nil:
					cursor = n
				case !errors.Is(err, logbook.ErrNotFound):
					return fmt.Errorf("load index: %w", err)
				}
			}
			cursor = max(min(cursor, total-1), 0)
			block := cursor / indexBlockSize
			rows, err := indexRows(ctx, s, limit, sort, block*indexBlockSize, indexBlockSize, tags)
			if err != nil {
				return fmt.Errorf("load index: %w", err)
			}
			msg.total, msg.cursor, msg.block, msg.rows = total, cursor, block, rows
			return nil
		}()
		return msg
	}
}

// limitIndexCmd returns a command that loads the index under limit, in the
// order of sort, as loadIndexCmd does, and reports it as an indexLimitMsg.
// The cursor stays on the QSO with the given ID if it matches, and
// otherwise goes to row 0.
func limitIndexCmd(ctx context.Context, s logbook.Store, gen int, limit indexLimit, sort logbook.Sort, id int64, tags bool) tea.Cmd {
	load := loadIndexCmd(ctx, s, gen, limit.expr, sort, id, 0, tags)
	return func() tea.Msg {
		msg, _ := load().(indexLoadedMsg)
		return indexLimitMsg{indexLoadedMsg: msg, limit: limit}
	}
}

// loadBlockCmd returns a command that loads one block of the rows matching
// limit, in the order of sort. A nil limit matches every QSO. When tags is
// true the rows carry their tags.
func loadBlockCmd(ctx context.Context, s logbook.Store, gen int, limit logbook.Expr, sort logbook.Sort, block int, tags bool) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, logbookTimeout)
		defer cancel()
		rows, err := indexRows(ctx, s, limit, sort, block*indexBlockSize, indexBlockSize, tags)
		if err != nil {
			err = fmt.Errorf("load rows %d–%d: %w", block*indexBlockSize+1, (block+1)*indexBlockSize, err)
		}
		return indexBlockMsg{gen: gen, block: block, rows: rows, err: err}
	}
}

// indexRows loads up to limit rows matching e, from offset in the order of
// sort. When tags is true it fills in the rows' tags, in one batched query.
func indexRows(ctx context.Context, s logbook.Store, e logbook.Expr, sort logbook.Sort, offset, limit int, tags bool) ([]logbook.QSO, error) {
	rows, err := s.Index(ctx, e, sort, offset, limit)
	if err != nil {
		return nil, err
	}
	if !tags || len(rows) == 0 {
		return rows, nil
	}
	ids := make([]int64, len(rows))
	for i, q := range rows {
		ids[i] = q.ID
	}
	byID, err := s.TagsFor(ctx, ids)
	if err != nil {
		return nil, fmt.Errorf("load index tags: %w", err)
	}
	for i := range rows {
		rows[i].Tags = byID[rows[i].ID]
	}
	return rows, nil
}

// wantsTags reports whether the index format shows tags, so its rows must
// be loaded with them.
func (x *index) wantsTags() bool {
	return x.format.Has(indexfmt.FieldTags)
}

// applyLoad replaces the cache with the result of a (re)load. The cursor
// keeps its place on screen when it can. It reports whether the rows were
// kept.
func (x *index) applyLoad(msg indexLoadedMsg) bool {
	if msg.gen != x.gen {
		return false
	}
	if msg.err != nil {
		x.err = msg.err
		return false
	}
	x.replace(msg)
	return true
}

// applyLimit adopts a new limit and the rows loaded under it. As in mutt,
// a limit no QSO matches is not adopted, and neither is one whose load
// failed: the index keeps its old limit and rows. It reports whether the
// limit was adopted.
func (x *index) applyLimit(msg indexLimitMsg) bool {
	if msg.gen != x.gen {
		return false
	}
	switch {
	case msg.err != nil:
		// x.err would hide the old rows, which are still good.
		x.msg = msg.err.Error()
		return false
	case msg.total == 0 && msg.limit.expr != nil:
		x.msg = msgNoMatch
		return false
	}
	x.limit = msg.limit
	// Blocks requested while the limit loaded hold rows of the old limit.
	x.gen++
	x.replace(msg.indexLoadedMsg)
	return true
}

// replace replaces the cache with the result of a successful (re)load. The
// cursor keeps its screen row, unless msg.keepTop, and the view then
// scrolls as little as possible to keep it on screen.
func (x *index) replace(msg indexLoadedMsg) {
	x.err = nil
	x.loaded = true
	x.total = msg.total
	x.blocks = map[int][]logbook.QSO{msg.block: msg.rows}
	x.pending = map[int]bool{}
	if !msg.keepTop {
		// The cursor keeps its screen row.
		x.top += msg.cursor - x.cursor
	}
	x.cursor = msg.cursor
	x.clampTop()
	x.scrollToCursor()
}

// restart drops the loads under way, which are no longer pending, so the
// next load supersedes them, and returns the ID of the QSO under the
// cursor, or 0 while its row loads. Model.layout requests the visible
// blocks again under the new gen after every update.
func (x *index) restart() int64 {
	x.gen++
	x.pending = map[int]bool{}
	// Every restart is followed by a full load, which sees any change to
	// the logbook made so far.
	x.settling, x.stale = false, false
	if q, ok := x.current(); ok {
		return q.ID
	}
	return 0
}

// settle ends the settling of a new limit or sort when msg, of the given
// gen, is its load, whether or not it is applied. It reports whether the
// logbook changed meanwhile, so the index must reload.
func (x *index) settle(gen int) bool {
	if !x.settling || gen != x.gen {
		return false
	}
	stale := x.stale
	x.settling, x.stale = false, false
	return stale
}

// applyBlock caches a loaded block. It reports whether the block was kept.
func (x *index) applyBlock(msg indexBlockMsg) bool {
	if msg.gen != x.gen {
		return false
	}
	if msg.err != nil {
		// Leave the block pending so it isn't retried on every update.
		x.err = msg.err
		return false
	}
	delete(x.pending, msg.block)
	x.blocks[msg.block] = msg.rows
	x.evict()
	return true
}

// evict drops the cached blocks farthest from the cursor until at most
// indexMaxBlocks remain.
func (x *index) evict() {
	here := x.cursor / indexBlockSize
	for len(x.blocks) > indexMaxBlocks {
		far, dist := 0, -1
		for b := range x.blocks {
			if d := max(b-here, here-b); d > dist {
				far, dist = b, d
			}
		}
		delete(x.blocks, far)
	}
}

// missing returns the blocks that the visible rows, give or take
// indexPrefetch rows, need and that are neither cached nor pending, and
// marks them pending.
func (x *index) missing() []int {
	if !x.loaded || x.total == 0 {
		return nil
	}
	lo := max(x.top-indexPrefetch, 0)
	hi := min(x.top+x.height+indexPrefetch, x.total) - 1
	var out []int
	for b := lo / indexBlockSize; b <= hi/indexBlockSize; b++ {
		if _, ok := x.blocks[b]; ok || x.pending[b] {
			continue
		}
		x.pending[b] = true
		out = append(out, b)
	}
	return out
}

// row returns row i if it is cached.
func (x index) row(i int) (logbook.QSO, bool) {
	rows := x.blocks[i/indexBlockSize]
	if i < 0 || i%indexBlockSize >= len(rows) {
		return logbook.QSO{}, false
	}
	return rows[i%indexBlockSize], true
}

// current returns the QSO under the cursor if it is cached.
func (x index) current() (logbook.QSO, bool) {
	if x.total == 0 {
		return logbook.QSO{}, false
	}
	return x.row(x.cursor)
}

// pageSize is the number of rows a page moves, at least one.
func (x index) pageSize() int {
	return max(x.height, 1)
}

// maxTop is the largest top that still fills the view.
func (x index) maxTop() int {
	return max(x.total-x.pageSize(), 0)
}

func (x *index) clampTop() {
	x.top = max(min(x.top, x.maxTop()), 0)
}

// scrollToCursor scrolls the view as little as possible to show the cursor.
func (x *index) scrollToCursor() {
	if x.cursor < x.top {
		x.top = x.cursor
	}
	if x.cursor >= x.top+x.pageSize() {
		x.top = x.cursor - x.pageSize() + 1
	}
	x.clampTop()
}

// setHeight changes the number of visible rows, keeping the cursor on the
// same row.
func (x *index) setHeight(h int) {
	x.height = max(h, 0)
	x.clampTop()
	x.scrollToCursor()
}

// moveTo moves the cursor to row i, clamped to the rows that exist.
func (x *index) moveTo(i int) {
	x.cursor = max(min(i, x.total-1), 0)
	x.scrollToCursor()
}

// next moves the cursor down one row.
func (x *index) next() {
	if x.cursor >= x.total-1 {
		x.msg = msgLastQSO
		return
	}
	x.moveTo(x.cursor + 1)
}

// prev moves the cursor up one row.
func (x *index) prev() {
	if x.cursor <= 0 {
		x.msg = msgFirstQSO
		return
	}
	x.moveTo(x.cursor - 1)
}

// scroll moves the view and the cursor n rows, down when n is positive.
func (x *index) scroll(n int) {
	switch {
	case n > 0 && x.cursor >= x.total-1:
		x.msg = msgLastPage
		return
	case n < 0 && x.cursor <= 0:
		x.msg = msgFirstPage
		return
	}
	x.top += n
	x.clampTop()
	x.moveTo(x.cursor + n)
}

func (x *index) nextPage() { x.scroll(x.pageSize()) }
func (x *index) prevPage() { x.scroll(-x.pageSize()) }
func (x *index) halfDown() { x.scroll(max(x.pageSize()/2, 1)) }
func (x *index) halfUp()   { x.scroll(-max(x.pageSize()/2, 1)) }

// nextLine scrolls the view down one row, keeping the cursor on screen.
func (x *index) nextLine() {
	if x.top >= x.maxTop() {
		x.msg = msgScrollDownEnd
		return
	}
	x.top++
	x.cursor = max(x.cursor, x.top)
}

// prevLine scrolls the view up one row, keeping the cursor on screen.
func (x *index) prevLine() {
	if x.top <= 0 {
		x.msg = msgScrollUpEnd
		return
	}
	x.top--
	x.cursor = min(x.cursor, x.top+x.pageSize()-1)
}

// visible is the number of rows on screen.
func (x index) visible() int {
	return max(min(x.pageSize(), x.total-x.top), 0)
}

func (x *index) topPage()    { x.moveTo(x.top) }
func (x *index) middlePage() { x.moveTo(x.top + (x.visible()-1)/2) }
func (x *index) bottomPage() { x.moveTo(x.top + x.visible() - 1) }
func (x *index) first()      { x.moveTo(0) }
func (x *index) last()       { x.moveTo(x.total - 1) }

// jump moves the cursor to row number n, counting from 1, and centers it.
func (x *index) jump(n int) error {
	if x.total == 0 {
		return errors.New("no QSOs to jump to")
	}
	if n < 1 || n > x.total {
		return fmt.Errorf("no QSO %d: enter 1–%s", n, formatCount(x.total))
	}
	x.cursor = n - 1
	x.top = x.cursor - x.pageSize()/2
	x.clampTop()
	return nil
}

// toggleMark marks or unmarks the QSO under the cursor, then moves to the
// next QSO. It does nothing while the row is loading.
func (x *index) toggleMark() {
	q, ok := x.current()
	if !ok {
		return
	}
	if x.marks[q.ID] {
		delete(x.marks, q.ID)
	} else {
		x.marks[q.ID] = true
	}
	if x.cursor < x.total-1 {
		x.moveTo(x.cursor + 1)
	}
}

// applyMarks marks or unmarks the QSOs a pattern matched and reports on the
// status line how many changed.
func (x *index) applyMarks(msg indexMarksMsg) {
	switch {
	case msg.err != nil:
		x.msg = msg.err.Error()
		return
	case len(msg.ids) == 0:
		x.msg = msgNoMatch
		return
	}
	n := 0
	for _, id := range msg.ids {
		if x.marks[id] != msg.add {
			n++
		}
		if msg.add {
			x.marks[id] = true
		} else {
			delete(x.marks, id)
		}
	}
	verb := "Unmarked "
	if msg.add {
		verb = "Marked "
	}
	x.msg = verb + countQSOs(n) + "."
}

// unmarkAll unmarks every QSO and reports how many on the status line.
func (x *index) unmarkAll() {
	x.msg = "Unmarked " + countQSOs(len(x.marks)) + "."
	clear(x.marks)
}

// countQSOs formats n QSOs, e.g. "1 QSO" or "1,234 QSOs".
func countQSOs(n int) string {
	if n == 1 {
		return "1 QSO"
	}
	return formatCount(n) + " QSOs"
}

// markPatternCmd returns a command that looks up the QSOs matching e, to
// mark when add is true and to unmark otherwise.
func markPatternCmd(ctx context.Context, s logbook.Store, e logbook.Expr, add bool) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, logbookTimeout)
		defer cancel()
		ids, err := s.IDs(ctx, e)
		if err != nil {
			verb := "unmark"
			if add {
				verb = "mark"
			}
			err = fmt.Errorf("%s QSOs: %w", verb, err)
		}
		return indexMarksMsg{ids: ids, add: add, err: err}
	}
}

// searchIndexCmd returns a command that searches the rows matching limit,
// in the order of sort, for the nearest QSO matching match after row from,
// or before it when backward is true. As in mutt, a search that reaches
// the end of the total rows wraps around to the other end. A nil limit
// matches every QSO.
func searchIndexCmd(ctx context.Context, s logbook.Store, gen int, limit, match logbook.Expr, sort logbook.Sort, from, total int, backward bool) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, logbookTimeout)
		defer cancel()
		msg := indexSearchMsg{gen: gen, backward: backward}
		row, err := s.Search(ctx, limit, match, sort, from, backward)
		if errors.Is(err, logbook.ErrNotFound) {
			wrapFrom := -1
			if backward {
				wrapFrom = total
			}
			row, err = s.Search(ctx, limit, match, sort, wrapFrom, backward)
			msg.wrapped = err == nil
		}
		if err != nil {
			msg.err = fmt.Errorf("search QSOs: %w", err)
		}
		msg.row = row
		return msg
	}
}

// applySearch moves the cursor to the row a search found, and reports on
// the status line a search that wrapped or found nothing.
func (x *index) applySearch(msg indexSearchMsg) {
	if msg.gen != x.gen {
		return
	}
	switch {
	case errors.Is(msg.err, logbook.ErrNotFound):
		x.msg = msgNotFound
		return
	case msg.err != nil:
		// x.err would hide the rows, which are still good.
		x.msg = msg.err.Error()
		return
	}
	x.moveTo(msg.row)
	switch {
	case !msg.wrapped:
	case msg.backward:
		x.msg = msgSearchWrapBottom
	default:
		x.msg = msgSearchWrapTop
	}
}

// submitPattern runs the pattern typed in a limit, mark, unmark or search
// prompt.
func (m *Model) submitPattern(kind promptKind, s string) (tea.Cmd, error) {
	switch kind {
	case promptSearch:
		return m.search(s, false)
	case promptSearchReverse:
		return m.search(s, true)
	case promptLimit:
		return m.limitIndex(s)
	case promptMark:
		return m.markPattern(s, true)
	case promptUnmark:
		return m.markPattern(s, false)
	}
	return nil, fmt.Errorf("prompt %d takes no pattern", kind)
}

// parsePattern parses s, reporting whether it is empty and whether it
// matches every QSO by being just ~A.
func parsePattern(s string) (e logbook.Expr, empty, all bool, err error) {
	if strings.TrimSpace(s) == "" {
		return nil, true, false, nil
	}
	e, err = pattern.Parse(s)
	if err != nil {
		// The error already starts "pattern:" and is shown under the prompt
		// as is.
		return nil, false, false, err
	}
	_, all = e.(logbook.All)
	return e, false, all, nil
}

// limitIndex returns a command that loads the index limited to the QSOs
// matching s. An empty s or ~A clears the limit.
func (m *Model) limitIndex(s string) (tea.Cmd, error) {
	e, empty, all, err := parsePattern(s)
	if err != nil {
		return nil, err
	}
	var limit indexLimit
	if !empty && !all {
		limit = indexLimit{expr: e, text: strings.TrimSpace(s)}
	}
	if limit.expr == nil && m.idx.limit.expr == nil {
		return nil, nil
	}
	id := m.idx.restart()
	m.idx.settling = true
	return limitIndexCmd(m.ctx, m.logbook, m.idx.gen, limit, m.idx.sort, id, m.idx.wantsTags()), nil
}

// markPattern returns a command that marks, when add is true, or unmarks the
// QSOs within the limit matching s. An empty s does nothing, and unmarking
// ~A with no limit unmarks every QSO at once.
func (m *Model) markPattern(s string, add bool) (tea.Cmd, error) {
	e, empty, all, err := parsePattern(s)
	switch {
	case err != nil:
		return nil, err
	case empty:
		return nil, nil
	case m.idx.limit.expr != nil:
		e = logbook.And{m.idx.limit.expr, e}
	case all && !add:
		m.idx.unmarkAll()
		return nil, nil
	}
	return markPatternCmd(m.ctx, m.logbook, e, add), nil
}

// search saves s as the index's search, in the given direction, and
// returns a command that runs it from the cursor. An empty s does nothing.
func (m *Model) search(s string, backward bool) (tea.Cmd, error) {
	e, empty, _, err := parsePattern(s)
	switch {
	case err != nil:
		return nil, err
	case empty:
		return nil, nil
	}
	m.idx.search = indexSearch{expr: e, text: strings.TrimSpace(s), backward: backward}
	return m.runSearch(backward), nil
}

// searchAgain returns a command that repeats the last search, in the
// opposite direction when opposite is true, without changing the direction
// n repeats it in.
func (m *Model) searchAgain(opposite bool) tea.Cmd {
	if m.idx.search.expr == nil {
		m.idx.msg = msgNoSearch
		return nil
	}
	return m.runSearch(m.idx.search.backward != opposite)
}

// runSearch returns a command that runs the index's search from the cursor,
// within the limit.
func (m *Model) runSearch(backward bool) tea.Cmd {
	x := &m.idx
	return searchIndexCmd(m.ctx, m.logbook, x.gen, x.limit.expr, x.search.expr, x.sort, x.cursor, x.total, backward)
}

// jump moves the index cursor to the row number typed in the jump prompt.
func (m *Model) jump(s string) error {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return fmt.Errorf("invalid QSO number %q: %w", s, numErr(err))
	}
	return m.idx.jump(n)
}
