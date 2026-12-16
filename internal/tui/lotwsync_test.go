package tui

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"runtime"
	"slices"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/lotw"
)

var (
	lotwSyncKey     = keyPress('W', 0)
	bulkLoTWSyncKey = keyPress('w', 0)
)

// lotwTestNow is the time the LoTW sync models take as now.
var lotwTestNow = time.Date(2026, 11, 28, 15, 0, 0, 0, time.UTC)

// fakeLoTWSyncer is a LoTWSyncer that reports the progress steps it is
// given and returns res and err. With block set, Run waits for its ctx to
// be canceled after the progress steps, and returns the context error.
type fakeLoTWSyncer struct {
	pending    int
	pendingErr error
	last       time.Time
	haveLast   bool
	steps      []lotw.Progress
	block      bool
	res        lotw.QSOSyncResult
	err        error

	mu         sync.Mutex
	pendingIDs [][]int64
	runIDs     [][]int64
	runErr     error
}

func (f *fakeLoTWSyncer) Pending(_ context.Context, ids []int64) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pendingIDs = append(f.pendingIDs, ids)
	return f.pending, f.pendingErr
}

func (f *fakeLoTWSyncer) LastSync(context.Context) (time.Time, bool, error) {
	return f.last, f.haveLast, nil
}

func (f *fakeLoTWSyncer) Run(ctx context.Context, ids []int64, progress func(lotw.Progress)) (lotw.QSOSyncResult, error) {
	f.mu.Lock()
	f.runIDs = append(f.runIDs, ids)
	f.mu.Unlock()
	for _, p := range f.steps {
		progress(p)
	}
	if f.block {
		<-ctx.Done()
		f.mu.Lock()
		f.runErr = ctx.Err()
		f.mu.Unlock()
		return f.res, fmt.Errorf("sync with LoTW: %w", ctx.Err())
	}
	return f.res, f.err
}

// runs returns the IDs each run was asked to sync.
func (f *fakeLoTWSyncer) runs() [][]int64 {
	f.mu.Lock()
	defer f.mu.Unlock()
	return slices.Clone(f.runIDs)
}

// newLoTWSyncModel returns a model on a logbook of 5 QSOs, syncing with
// LoTW through s unless it is nil, with QSOs 5 and 4 marked.
func newLoTWSyncModel(t *testing.T, s LoTWSyncer) Model {
	t.Helper()
	store := newPatternStore(t, 5)
	opts := []Option{WithLogbook(store)}
	if s != nil {
		opts = append(opts, WithLoTWSync(s))
	}
	m := New(t.Context(), opts...)
	m.now = func() time.Time { return lotwTestNow }
	m = runIndex(t, m, m.Init())
	m, cmd := update(t, m, tea.WindowSizeMsg{Width: 120, Height: 24})
	m = runIndex(t, m, cmd)
	m = press(t, m, toggleKey, toggleKey)
	require.Len(t, m.idx.marks, 2)
	return m
}

// cmdLoop runs commands the way the Bubble Tea runtime does, each in its
// own goroutine, so a command may block until another one runs.
type cmdLoop struct {
	t       *testing.T
	msgs    chan tea.Msg
	pending int
}

func newCmdLoop(t *testing.T) *cmdLoop {
	return &cmdLoop{t: t, msgs: make(chan tea.Msg, 256)}
}

// spawn runs cmd in a goroutine.
func (l *cmdLoop) spawn(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	l.pending++
	go func() { l.msgs <- cmd() }()
}

// next returns the next message, running the commands of a batch, and
// false once every command has returned.
func (l *cmdLoop) next() (tea.Msg, bool) {
	l.t.Helper()
	for l.pending > 0 {
		select {
		case msg := <-l.msgs:
			l.pending--
			switch msg := msg.(type) {
			case nil:
			case tea.BatchMsg:
				for _, c := range msg {
					l.spawn(c)
				}
			default:
				return msg, true
			}
		case <-time.After(5 * time.Second):
			require.FailNow(l.t, "timed out waiting for a command")
		}
	}
	return nil, false
}

// driveLoTWSync feeds the messages of cmd, and of the commands they lead
// to, to m until every command returns. It calls hook, unless it is nil,
// after each message, and returns the progress texts shown along the way.
func driveLoTWSync(t *testing.T, m Model, cmd tea.Cmd, hook func(m Model, msg tea.Msg) (Model, tea.Cmd)) (Model, []string) {
	t.Helper()
	l := newCmdLoop(t)
	l.spawn(cmd)
	var progress []string
	for {
		msg, ok := l.next()
		if !ok {
			return m, progress
		}
		var next tea.Cmd
		m, next = update(t, m, msg)
		l.spawn(next)
		if _, ok := msg.(lotwSyncProgressMsg); ok {
			progress = append(progress, m.idx.progress)
		}
		if hook != nil {
			m, next = hook(m, msg)
			l.spawn(next)
		}
	}
}

// ask presses keys and runs the LoTW question they lead to.
func ask(t *testing.T, m Model, keys ...tea.KeyPressMsg) Model {
	t.Helper()
	for i, k := range keys {
		var cmd tea.Cmd
		m, cmd = update(t, m, k)
		if i < len(keys)-1 {
			m = runIndex(t, m, cmd)
			continue
		}
		for _, msg := range collectMsgs(cmd) {
			switch msg.(type) {
			case lotwSyncAskMsg, indexLoadedMsg, indexBlockMsg:
				var next tea.Cmd
				m, next = update(t, m, msg)
				m = runIndex(t, m, next)
			}
		}
	}
	return m
}

func TestLoTWSyncKeysNeedASyncer(t *testing.T) {
	m := newLoTWSyncModel(t, nil)
	assert.NotContains(t, helpText(m), "sync with LoTW")
	assert.NotContains(t, helpText(m), ";w")

	m = ask(t, m, lotwSyncKey)
	assert.Equal(t, promptNone, m.prompt, "W does nothing without LoTW")
	m = press(t, m, prefixKey, bulkLoTWSyncKey)
	assert.Equal(t, promptNone, m.prompt)
	assert.Contains(t, statusLine(t, m), "w does not apply to marked QSOs.")

	m = newLoTWSyncModel(t, &fakeLoTWSyncer{})
	assert.Contains(t, helpText(m), "sync with LoTW")
	assert.Contains(t, helpText(m), ";w")
	assert.Contains(t, helpText(m), "sync marked with LoTW")
	m = press(t, m, enter())
	require.True(t, m.pager.open)
	assert.Contains(t, helpText(m), ";w", "the pager lists ;w too")
}

func TestLoTWSyncQuestion(t *testing.T) {
	tests := []struct {
		name string
		f    *fakeLoTWSyncer
		keys []tea.KeyPressMsg
		want string
	}{
		{
			name: "pending",
			f:    &fakeLoTWSyncer{pending: 450},
			keys: []tea.KeyPressMsg{lotwSyncKey},
			want: "Sync 450 pending QSOs with LoTW? [y/N]",
		},
		{
			name: "one pending",
			f:    &fakeLoTWSyncer{pending: 1},
			keys: []tea.KeyPressMsg{lotwSyncKey},
			want: "Sync 1 pending QSO with LoTW? [y/N]",
		},
		{
			name: "nothing pending",
			f:    &fakeLoTWSyncer{},
			keys: []tea.KeyPressMsg{lotwSyncKey},
			want: "Nothing to upload. Download LoTW confirmations? [y/N]",
		},
		{
			name: "recent sync",
			f:    &fakeLoTWSyncer{pending: 3, last: lotwTestNow.Add(-12 * time.Minute), haveLast: true},
			keys: []tea.KeyPressMsg{lotwSyncKey},
			want: "Sync 3 pending QSOs with LoTW? Last sync 12 min ago. [y/N]",
		},
		{
			name: "very recent sync",
			f:    &fakeLoTWSyncer{pending: 3, last: lotwTestNow.Add(-20 * time.Second), haveLast: true},
			keys: []tea.KeyPressMsg{lotwSyncKey},
			want: "Sync 3 pending QSOs with LoTW? Last sync less than a minute ago. [y/N]",
		},
		{
			name: "old sync",
			f:    &fakeLoTWSyncer{pending: 3, last: lotwTestNow.Add(-2 * time.Hour), haveLast: true},
			keys: []tea.KeyPressMsg{lotwSyncKey},
			want: "Sync 3 pending QSOs with LoTW? [y/N]",
		},
		{
			name: "marked",
			f:    &fakeLoTWSyncer{pending: 1},
			keys: []tea.KeyPressMsg{prefixKey, bulkLoTWSyncKey},
			want: "Sync 2 marked QSOs with LoTW (1 pending)? [y/N]",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newLoTWSyncModel(t, tt.f)
			m = ask(t, m, tt.keys...)
			require.Equal(t, promptConfirm, m.prompt)
			assert.Contains(t, plain(m.footerView()), tt.want)
		})
	}
}

func TestLoTWSyncPendingIDs(t *testing.T) {
	f := &fakeLoTWSyncer{}
	m := newLoTWSyncModel(t, f)
	ask(t, m, lotwSyncKey)
	ask(t, m, prefixKey, bulkLoTWSyncKey)
	assert.Equal(t, [][]int64{nil, {4, 5}}, f.pendingIDs, "W counts the whole logbook, ;w the marked QSOs")
}

func TestLoTWSyncPendingError(t *testing.T) {
	f := &fakeLoTWSyncer{pendingErr: errors.New("lotw: certificate x.p12 is readable by others")}
	m := newLoTWSyncModel(t, f)
	m = ask(t, m, lotwSyncKey)
	assert.Equal(t, promptNone, m.prompt, "no question opens")
	assert.Contains(t, statusLine(t, m), "LoTW sync: lotw: certificate x.p12 is readable by others")
}

func TestLoTWSyncDecline(t *testing.T) {
	f := &fakeLoTWSyncer{pending: 2}
	m := newLoTWSyncModel(t, f)
	m = ask(t, m, lotwSyncKey)

	m, cmd := update(t, m, keyPress('n', 0))
	m, _ = driveLoTWSync(t, m, cmd, nil)

	assert.Equal(t, promptNone, m.prompt)
	assert.Nil(t, m.lotwSync)
	assert.Empty(t, f.runs(), "no sync runs")
	assert.Len(t, m.idx.marks, 2)
}

func TestLoTWSyncRuns(t *testing.T) {
	f := &fakeLoTWSyncer{
		pending: 450,
		steps: []lotw.Progress{
			{Phase: lotw.PhaseUpload, Done: 0, Total: 1200},
			{Phase: lotw.PhaseUpload, Done: 1200, Total: 1200},
			{Phase: lotw.PhaseDownload},
		},
		res: lotw.QSOSyncResult{
			Uploaded:  312,
			Skipped:   map[lotw.SkipReason]int{lotw.SkipNoCertificate: 9},
			Confirmed: 41,
			Unmatched: 2,
			Processed: []int64{1, 2, 3, 4, 5},
		},
	}
	m := newLoTWSyncModel(t, f)
	m = ask(t, m, lotwSyncKey)

	m, cmd := update(t, m, keyPress('y', 0))
	require.NotNil(t, m.lotwSync, "the sync runs")
	assert.Contains(t, statusLine(t, m), "Syncing with LoTW… esc to stop")
	m, progress := driveLoTWSync(t, m, cmd, nil)

	assert.Equal(t, []string{
		"Uploading 0/1,200… esc to stop",
		"Uploading 1,200/1,200… esc to stop",
		"Downloading confirmations… esc to stop",
	}, progress)
	assert.Nil(t, m.lotwSync, "the sync is done")
	assert.Equal(t, [][]int64{nil}, f.runs(), "W syncs the whole logbook")
	assert.Contains(t, statusLine(t, m), "312 uploaded, 9 skipped (no certificate), 41 confirmed, 2 unmatched")
	assert.NotContains(t, statusLine(t, m), "esc to stop")
	assert.Len(t, m.idx.marks, 2, "W leaves the marks alone")
}

// TestLoTWSyncProgressBeforeDone checks that every progress update of a
// sync is shown before the sync is reported done. With one P, the done
// message used to overtake the last progress update every time.
func TestLoTWSyncProgressBeforeDone(t *testing.T) {
	prev := runtime.GOMAXPROCS(1)
	t.Cleanup(func() { runtime.GOMAXPROCS(prev) })

	steps := []lotw.Progress{
		{Phase: lotw.PhaseUpload, Done: 0, Total: 2},
		{Phase: lotw.PhaseUpload, Done: 2, Total: 2},
		{Phase: lotw.PhaseDownload},
	}
	want := []string{
		"Uploading 0/2… esc to stop",
		"Uploading 2/2… esc to stop",
		"Downloading confirmations… esc to stop",
	}
	for range 50 {
		f := &fakeLoTWSyncer{pending: 2, steps: steps, res: lotw.QSOSyncResult{Uploaded: 2}}
		m := newLoTWSyncModel(t, f)
		m = ask(t, m, lotwSyncKey)
		m, cmd := update(t, m, keyPress('y', 0))
		done := false
		m, progress := driveLoTWSync(t, m, cmd, func(m Model, msg tea.Msg) (Model, tea.Cmd) {
			if _, ok := msg.(lotwSyncDoneMsg); ok {
				done = true
			}
			return m, nil
		})
		require.True(t, done, "the sync reports done")
		require.Equal(t, want, progress, "each progress update is shown before the sync is done")
		require.Nil(t, m.lotwSync)
	}
}

func TestLoTWSyncFailsBeforeProgress(t *testing.T) {
	f := &fakeLoTWSyncer{pending: 2, err: fmt.Errorf("sync with LoTW: lotw: report: %w", lotw.ErrAuth)}
	m := newLoTWSyncModel(t, f)
	m = ask(t, m, lotwSyncKey)
	m, cmd := update(t, m, keyPress('y', 0))
	m, progress := driveLoTWSync(t, m, cmd, nil)

	assert.Empty(t, progress, "the sync reported no progress")
	assert.Nil(t, m.lotwSync, "the sync is done")
	assert.Contains(t, statusLine(t, m), "LoTW sync stopped: LoTW login failed")
}

func TestLoTWSyncMarked(t *testing.T) {
	f := &fakeLoTWSyncer{
		pending: 1,
		res:     lotw.QSOSyncResult{Uploaded: 1, Skipped: map[lotw.SkipReason]int{lotw.SkipNoCertificate: 1}, Processed: []int64{5}},
	}
	m := newLoTWSyncModel(t, f)
	m = ask(t, m, prefixKey, bulkLoTWSyncKey)

	m, cmd := update(t, m, keyPress('y', 0))
	m, _ = driveLoTWSync(t, m, cmd, nil)

	assert.Equal(t, [][]int64{{4, 5}}, f.runs(), "the marked QSOs are synced")
	assert.Equal(t, map[int64]bool{4: true}, m.idx.marks, "the skipped QSO stays marked")
	assert.Contains(t, statusLine(t, m), "1 uploaded, 1 skipped (no certificate), 0 confirmed")
}

func TestLoTWSyncErrorKeepsMarks(t *testing.T) {
	urlErr := &url.Error{Op: "Get", URL: "https://lotw.arrl.org/lotwuser/lotwreport.adi", Err: errors.New("connection refused")}
	tests := []struct {
		name string
		res  lotw.QSOSyncResult
		err  error
		want string
	}{
		{
			name: "bad login",
			err:  fmt.Errorf("sync with LoTW: lotw: report: %w", lotw.ErrAuth),
			want: "LoTW sync stopped: LoTW login failed",
		},
		{
			name: "rate limit",
			err:  fmt.Errorf("sync with LoTW: lotw: report: %w", lotw.ErrRateLimit),
			want: "LoTW sync stopped: LoTW request limit reached",
		},
		{
			name: "network",
			res:  lotw.QSOSyncResult{Uploaded: 30},
			err:  fmt.Errorf("sync with LoTW: lotw: report: %w", urlErr),
			want: "30 uploaded, 0 confirmed, stopped: LoTW unreachable",
		},
		{
			name: "other",
			err:  fmt.Errorf("sync with LoTW: lotw: upload: %w: duplicate file", lotw.ErrUploadRejected),
			want: "LoTW sync stopped: sync with LoTW: lotw: upload: rejected: duplicate file",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeLoTWSyncer{pending: 2, res: tt.res, err: tt.err}
			m := newLoTWSyncModel(t, f)
			m = ask(t, m, prefixKey, bulkLoTWSyncKey)
			m, cmd := update(t, m, keyPress('y', 0))
			m, _ = driveLoTWSync(t, m, cmd, nil)

			assert.Nil(t, m.lotwSync)
			assert.Contains(t, statusLine(t, m), tt.want)
			assert.Len(t, m.idx.marks, 2, "a sync that stops leaves every QSO marked")
		})
	}
}

func TestLoTWSyncEscStops(t *testing.T) {
	f := &fakeLoTWSyncer{
		pending: 2,
		steps:   []lotw.Progress{{Phase: lotw.PhaseUpload, Done: 0, Total: 2}},
		block:   true,
		res:     lotw.QSOSyncResult{Uploaded: 1, Skipped: map[lotw.SkipReason]int{}},
	}
	m := newLoTWSyncModel(t, f)
	m = ask(t, m, prefixKey, bulkLoTWSyncKey)
	m, cmd := update(t, m, keyPress('y', 0))

	stopped := false
	m, _ = driveLoTWSync(t, m, cmd, func(m Model, msg tea.Msg) (Model, tea.Cmd) {
		if _, ok := msg.(lotwSyncProgressMsg); !ok || stopped {
			return m, nil
		}
		stopped = true
		m, cmd := update(t, m, esc())
		assert.Contains(t, statusLine(t, m), "Stopping…")
		assert.NotNil(t, m.lotwSync, "the sync runs until Run returns")
		return m, cmd
	})

	require.True(t, stopped)
	assert.ErrorIs(t, f.runErr, context.Canceled, "esc cancels the sync")
	assert.Nil(t, m.lotwSync)
	assert.Contains(t, statusLine(t, m), "1 uploaded, 0 confirmed, stopped: canceled")
	assert.Len(t, m.idx.marks, 2)
}

func TestLoTWSyncOneAtATime(t *testing.T) {
	f := &fakeLoTWSyncer{pending: 2, block: true}
	m := newLoTWSyncModel(t, f)
	m = ask(t, m, lotwSyncKey)
	m, cmd := update(t, m, keyPress('y', 0))
	require.NotNil(t, m.lotwSync)

	l := newCmdLoop(t)
	l.spawn(cmd)

	m = ask(t, m, lotwSyncKey)
	assert.Equal(t, promptNone, m.prompt)
	assert.Contains(t, statusLine(t, m), "A LoTW sync is already running.")
	m = ask(t, m, prefixKey, bulkLoTWSyncKey)
	assert.Equal(t, promptNone, m.prompt)
	assert.Contains(t, statusLine(t, m), "A LoTW sync is already running.")

	m, stop := update(t, m, esc())
	l.spawn(stop)
	for {
		msg, ok := l.next()
		if !ok {
			break
		}
		var next tea.Cmd
		m, next = update(t, m, msg)
		l.spawn(next)
	}
	assert.Nil(t, m.lotwSync)
	assert.Len(t, f.runs(), 1)
}

func TestLoTWSyncQuitWaits(t *testing.T) {
	f := &fakeLoTWSyncer{pending: 2, block: true}
	m := newLoTWSyncModel(t, f)
	m = ask(t, m, lotwSyncKey)
	m, cmd := update(t, m, keyPress('y', 0))
	require.NotNil(t, m.lotwSync)
	l := newCmdLoop(t)
	l.spawn(cmd)

	m, qcmd := update(t, m, keyPress('q', 0))
	assert.NotContains(t, collectMsgs(qcmd), tea.QuitMsg{}, "q doesn't stop an upload midway")
	assert.Contains(t, statusLine(t, m), "A LoTW sync is running; esc stops it.")
	require.NotNil(t, m.lotwSync)

	_, qcmd = update(t, m, keyPress('c', tea.ModCtrl))
	require.NotNil(t, qcmd)
	assert.IsType(t, tea.QuitMsg{}, qcmd(), "ctrl+c still quits")

	// ctrl+c canceled the sync, so its commands return.
	for {
		if _, ok := l.next(); !ok {
			break
		}
	}
	assert.ErrorIs(t, f.runErr, context.Canceled)
}

func TestSyncsRunOneAtATime(t *testing.T) {
	f := &fakeLoTWSyncer{pending: 2}
	m := newLoTWSyncModel(t, f)

	// A callbook sync keeps a LoTW sync from starting.
	m.sync = &callbookSync{ids: []int64{4, 5}, cancel: func() {}}
	m, cmd := m.askLoTWSync(nil)
	assert.Nil(t, cmd)
	assert.Equal(t, msgSyncRunning, m.idx.msg)
	m, _ = m.startLoTWSync(nil)
	assert.Nil(t, m.lotwSync)
	m.sync = nil

	// A LoTW sync keeps a callbook sync from starting.
	m.lotwSync = &lotwSyncRun{cancel: func() {}}
	m, _ = m.askSync([]int64{1})
	assert.Equal(t, promptNone, m.prompt)
	assert.Equal(t, msgLoTWSyncRunning, m.idx.msg)
	m, _ = m.startSync([]int64{1})
	assert.Nil(t, m.sync)
}
