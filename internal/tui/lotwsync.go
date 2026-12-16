package tui

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jstewart/jstlogger/internal/lotw"
)

const (
	// msgLoTWSyncRunning is the status message for W and ;w while a sync
	// with LoTW runs.
	msgLoTWSyncRunning = "A LoTW sync is already running."
	// msgLoTWSyncQuit is the status message for q while a sync with LoTW
	// runs.
	msgLoTWSyncQuit = "A LoTW sync is running; esc stops it."
	// recentLoTWSync is how long after a sync the question for the next
	// one says when the last one ran. The ARRL asks for no more than one
	// sync every hour or two.
	recentLoTWSync = time.Hour
)

// LoTWSyncer uploads QSOs to LoTW and downloads their confirmations. A nil
// ids means the whole logbook, and otherwise only the QSOs with those IDs.
type LoTWSyncer interface {
	// Pending returns how many of the QSOs need uploading.
	Pending(ctx context.Context, ids []int64) (int, error)
	// LastSync returns when QSOs were last synced, and false if they
	// never were.
	LastSync(ctx context.Context) (time.Time, bool, error)
	// Run syncs the QSOs, calling progress as the sync advances, and
	// returns the result so far with any error that stopped it.
	Run(ctx context.Context, ids []int64, progress func(lotw.Progress)) (lotw.QSOSyncResult, error)
}

// WithLoTWSync syncs QSOs with LoTW through s, on W for the whole logbook
// and on ;w for the marked QSOs. Without it both keys are disabled.
func WithLoTWSync(s LoTWSyncer) Option {
	return func(m *Model) {
		m.lotwSyncer = s
	}
}

// lotwSyncRun is a running sync with LoTW.
type lotwSyncRun struct {
	// gen numbers the runs, so a message of an earlier one is dropped.
	gen int
	// marked reports that the run syncs the marked QSOs, which are
	// unmarked once synced.
	marked bool
	// progress carries the progress of the run from the goroutine that
	// syncs to the UI, and done carries its outcome once progress closes,
	// so the UI applies every update before it ends the run.
	progress chan lotw.Progress
	done     chan lotwSyncDoneMsg
	// cancel stops the run, and canceled reports that esc stopped it.
	cancel   context.CancelFunc
	canceled bool
}

// lotwSyncAskMsg carries what the question before a sync with LoTW tells:
// the number of pending QSOs among ids and the time of the last sync.
type lotwSyncAskMsg struct {
	ids     []int64
	pending int
	last    time.Time
	synced  bool
	err     error
}

// lotwSyncProgressMsg reports the progress of run gen of the sync.
type lotwSyncProgressMsg struct {
	gen      int
	progress lotw.Progress
}

// lotwSyncDoneMsg reports the outcome of run gen of the sync.
type lotwSyncDoneMsg struct {
	gen int
	res lotw.QSOSyncResult
	err error
}

// askLoTWSync looks up what the question before syncing the QSOs with the
// given IDs needs, and then asks it. A nil ids means the whole logbook.
// Only one sync runs at a time.
func (m Model) askLoTWSync(ids []int64) (Model, tea.Cmd) {
	if busy := m.syncRunning(); busy != "" {
		m.idx.msg = busy
		return m, nil
	}
	return m, lotwSyncAskCmd(m.ctx, m.lotwSyncer, ids)
}

// lotwSyncAskCmd returns a command that counts the pending QSOs among ids
// and looks up the time of the last sync.
func lotwSyncAskCmd(ctx context.Context, s LoTWSyncer, ids []int64) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, logbookTimeout)
		defer cancel()
		msg := lotwSyncAskMsg{ids: ids}
		var err error
		if msg.pending, err = s.Pending(ctx, ids); err != nil {
			msg.err = fmt.Errorf("LoTW sync: %w", err)
			return msg
		}
		if msg.last, msg.synced, err = s.LastSync(ctx); err != nil {
			msg.err = fmt.Errorf("LoTW sync: %w", err)
		}
		return msg
	}
}

// applyLoTWSyncAsk asks whether to sync the QSOs msg counted. A yes syncs
// them.
func (m Model) applyLoTWSyncAsk(msg lotwSyncAskMsg) (Model, tea.Cmd) {
	switch {
	case msg.err != nil:
		m.idx.msg = msg.err.Error()
		return m, nil
	case m.syncRunning() != "":
		m.idx.msg = m.syncRunning()
		return m, nil
	}
	return m.askConfirm(m.lotwSyncQuestion(msg), func(m Model) (Model, tea.Cmd) {
		return m.startLoTWSync(msg.ids)
	}), nil
}

// lotwSyncQuestion returns the y/N question for msg, such as "Sync 450
// pending QSOs with LoTW? Last sync 12 min ago. [y/N]". It says when the
// last sync ran only when that was less than recentLoTWSync ago.
func (m Model) lotwSyncQuestion(msg lotwSyncAskMsg) string {
	var q string
	switch {
	case msg.ids != nil:
		q = fmt.Sprintf("Sync %s with LoTW (%s pending)?", countQSOsAs(len(msg.ids), "marked"), formatCount(msg.pending))
	case msg.pending > 0:
		q = fmt.Sprintf("Sync %s with LoTW?", countQSOsAs(msg.pending, "pending"))
	default:
		q = "Nothing to upload. Download LoTW confirmations?"
	}
	if since := max(m.now().Sub(msg.last), 0); msg.synced && since < recentLoTWSync {
		if minutes := int(since / time.Minute); minutes > 0 {
			q += fmt.Sprintf(" Last sync %d min ago.", minutes)
		} else {
			q += " Last sync less than a minute ago."
		}
	}
	return q + " [y/N]"
}

// syncRunning returns the status message saying that a sync is already
// running, or "" when none is. Only one sync, with the callbook or with
// LoTW, runs at a time, since both show their progress on the status line.
func (m Model) syncRunning() string {
	switch {
	case m.sync != nil:
		return msgSyncRunning
	case m.lotwSync != nil:
		return msgLoTWSyncRunning
	}
	return ""
}

// countQSOsAs returns n QSOs described by adj, such as "1 marked QSO" or
// "450 pending QSOs".
func countQSOsAs(n int, adj string) string {
	if n == 1 {
		return "1 " + adj + " QSO"
	}
	return formatCount(n) + " " + adj + " QSOs"
}

// startLoTWSync starts syncing the QSOs with the given IDs with LoTW. A nil
// ids means the whole logbook.
func (m Model) startLoTWSync(ids []int64) (Model, tea.Cmd) {
	if busy := m.syncRunning(); busy != "" {
		m.idx.msg = busy
		return m, nil
	}
	m.lotwSyncGen++
	ctx, cancel := context.WithCancel(m.ctx)
	r := &lotwSyncRun{
		gen:      m.lotwSyncGen,
		marked:   ids != nil,
		progress: make(chan lotw.Progress),
		done:     make(chan lotwSyncDoneMsg, 1),
		cancel:   cancel,
	}
	m.lotwSync = r
	m.idx.progress = "Syncing with LoTW… esc to stop"
	return m, tea.Batch(
		runLoTWSyncCmd(ctx, m.lotwSyncer, r.gen, ids, r.progress, r.done),
		waitLoTWProgressCmd(r.gen, r.progress, r.done),
	)
}

// runLoTWSyncCmd returns a command that syncs the QSOs with the given IDs
// for run gen, sending its progress on progress. When the sync returns, it
// puts the outcome on done, which must have room for it, and then closes
// progress; the command itself returns no message, so the outcome reaches
// the UI only through waitLoTWProgressCmd, after every progress update.
// Each send waits for the UI to take it, unless ctx is canceled first.
func runLoTWSyncCmd(ctx context.Context, s LoTWSyncer, gen int, ids []int64, progress chan<- lotw.Progress, done chan<- lotwSyncDoneMsg) tea.Cmd {
	return func() tea.Msg {
		res, err := s.Run(ctx, ids, func(p lotw.Progress) {
			select {
			case progress <- p:
			case <-ctx.Done():
			}
		})
		done <- lotwSyncDoneMsg{gen: gen, res: res, err: err}
		close(progress)
		return nil
	}
}

// waitLoTWProgressCmd returns a command that waits for the next progress
// of run gen. Once the run has closed progress, it returns the run's
// outcome from done instead.
func waitLoTWProgressCmd(gen int, progress <-chan lotw.Progress, done <-chan lotwSyncDoneMsg) tea.Cmd {
	return func() tea.Msg {
		p, ok := <-progress
		if !ok {
			return <-done
		}
		return lotwSyncProgressMsg{gen: gen, progress: p}
	}
}

// applyLoTWProgress shows the progress of the running sync and waits for
// more. A message of an earlier run is dropped.
func (m Model) applyLoTWProgress(msg lotwSyncProgressMsg) (Model, tea.Cmd) {
	r := m.lotwSync
	if r == nil || msg.gen != r.gen {
		return m, nil
	}
	if !r.canceled {
		m.idx.progress = lotwProgressText(msg.progress)
	}
	return m, waitLoTWProgressCmd(r.gen, r.progress, r.done)
}

// lotwProgressText returns the status of a sync at p, such as "Uploading
// 120/450… esc to stop".
func lotwProgressText(p lotw.Progress) string {
	if p.Phase == lotw.PhaseUpload {
		return "Uploading " + formatCount(p.Done) + "/" + formatCount(p.Total) + "… esc to stop"
	}
	return p.Phase.String() + "… esc to stop"
}

// stopLoTWSync stops the running sync on esc. The sync finishes once Run
// returns.
func (m Model) stopLoTWSync() Model {
	m.lotwSync.cancel()
	m.lotwSync.canceled = true
	m.idx.progress = "Stopping…"
	return m
}

// applyLoTWSyncDone ends the running sync and sums it up on the status
// line. A sync of the marked QSOs that finishes unmarks the QSOs it
// processed; one that stops early leaves every QSO marked. The index
// reloads when the sync changed any QSO. A message of an earlier run is
// dropped.
func (m Model) applyLoTWSyncDone(msg lotwSyncDoneMsg) (Model, tea.Cmd) {
	r := m.lotwSync
	if r == nil || msg.gen != r.gen {
		return m, nil
	}
	r.cancel()
	m.lotwSync = nil
	m.idx.progress = ""
	var unmark []int64
	if msg.err == nil && r.marked {
		unmark = msg.res.Processed
	}
	return m.applyBulk(indexBulkMsg{
		status: lotwSyncSummary(msg.res, msg.err, r.canceled),
		unmark: unmark,
		reload: msg.res.Uploaded > 0 || msg.res.Confirmed > 0,
	})
}

// lotwSyncSummary describes the outcome of a sync in one line, such as
// "312 uploaded, 9 skipped (no certificate), 41 confirmed" or "30
// uploaded, 0 confirmed, stopped: LoTW unreachable". A sync stopped before
// it did anything reads "LoTW sync stopped: LoTW login failed".
func lotwSyncSummary(res lotw.QSOSyncResult, err error, canceled bool) string {
	if err == nil {
		return res.Summary()
	}
	why := "canceled"
	if !canceled {
		why = lotwFailure(err)
	}
	skipped := 0
	for _, n := range res.Skipped {
		skipped += n
	}
	if res.Uploaded == 0 && res.Confirmed == 0 && skipped == 0 {
		return "LoTW sync stopped: " + why
	}
	return res.Summary() + ", stopped: " + why
}

// lotwFailure returns a short reason for err, which stopped a sync: a bad
// login, the request limit or an unreachable LoTW, or else the error
// itself.
func lotwFailure(err error) string {
	var urlErr *url.Error
	switch {
	case errors.Is(err, lotw.ErrAuth):
		return "LoTW login failed"
	case errors.Is(err, lotw.ErrRateLimit):
		return "LoTW request limit reached"
	case errors.Is(err, context.DeadlineExceeded), errors.As(err, &urlErr):
		return "LoTW unreachable"
	default:
		return err.Error()
	}
}
