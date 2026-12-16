package tui

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/jstewart/jstlogger/internal/logbook"
	"github.com/jstewart/jstlogger/internal/qsoentry"
)

// entrySavedMsg reports a QSO saved, or the error saving it, and whether
// the screen closes.
type entrySavedMsg struct {
	qso   logbook.QSO
	close bool
	err   error
}

// editLoadedMsg carries the stored QSO to open in the form for editing, or
// the error loading it.
type editLoadedMsg struct {
	qso logbook.QSO
	err error
}

// editCurrent returns a command that loads the QSO under the index cursor,
// which is also the one the pager shows, to open it in the form. It does
// nothing while the row is loading.
func (m Model) editCurrent() tea.Cmd {
	q, ok := m.idx.current()
	if !ok || m.logbook == nil {
		return nil
	}
	return loadEditCmd(m.ctx, m.logbook, q.ID)
}

// loadEditCmd returns a command that loads the stored QSO with the given ID
// for editing.
func loadEditCmd(ctx context.Context, s logbook.Store, id int64) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, logbookTimeout)
		defer cancel()
		q, err := s.Get(ctx, id)
		if err != nil {
			return editLoadedMsg{err: fmt.Errorf("load QSO %d to edit: %w", id, err)}
		}
		return editLoadedMsg{qso: q}
	}
}

// applyEditLoaded opens the loaded QSO in the form, or shows the error
// loading it on the index status line. A QSO landing once the screen is
// already open is dropped.
func (m Model) applyEditLoaded(msg editLoadedMsg) (Model, tea.Cmd) {
	if m.entry.open {
		return m, nil
	}
	if msg.err != nil {
		m.idx.msg = msg.err.Error()
		return m, nil
	}
	return m.openEdit(msg.qso)
}

// openEdit opens the screen on the stored QSO q, in post mode, with every
// tab filled in from q, and loads the logbook's tags. The Station tab shows
// q's own values rather than a profile's, though picking a profile still
// fills them in. The rig is never applied, and the clock does not run.
func (m Model) openEdit(q logbook.QSO) (Model, tea.Cmd) {
	e := newEntry(m.styles.dark)
	e.now = m.now
	e.dxccLookup = m.dxcc
	e.setStations(m.stations)
	e.editing, e.orig = true, q
	e.setForm(qsoentry.Load(q))
	// The stored values are the form's own, not unsaved changes.
	e.base = e.form()
	e.open = true
	e.gen = m.entry.gen + 1
	e.tags = m.entry.tags
	e.dataMode, e.dataSubmode = m.entry.dataMode, m.entry.dataSubmode
	cmd := e.focusField(qsoentry.Date)
	m.entry = e
	return m, tea.Batch(cmd, loadTagsCmd(m.ctx, m.logbook))
}

// saveEntry saves the form as a new QSO, then clears it for the next QSO or,
// when closeAfter is true, closes the screen. While editing, it saves the form
// over the stored QSO instead, keeping what the form doesn't show. A new
// QSO whose call the callbook could not be reached for is tagged
// callinfo.PendingTag, to sync with the callbook later. A form that fails
// validation shows its errors, with focus on the first field in error, on
// its tab, and is not saved.
func (m Model) saveEntry(closeAfter bool) (Model, tea.Cmd) {
	e := &m.entry
	if e.saving {
		return m, nil
	}
	now := m.now()
	e.tickClock(now)
	e.canonicalize()
	f := e.withOff(e.form())
	if e.live {
		// The QSO ends as it is saved. The form keeps no time off, so a
		// save that fails leaves none behind.
		f[qsoentry.DateOff] = now.UTC().Format(entryDateLayout)
		f[qsoentry.TimeOff] = now.UTC().Format(entryTimeLayout)
	}
	var q logbook.QSO
	var err error
	if e.editing {
		q, err = qsoentry.Edit(f, e.orig, now)
	} else {
		q, err = qsoentry.Build(f, now)
	}
	if errs, ok := errors.AsType[qsoentry.Errors](err); ok {
		e.errs = errs
		fs := errs.Fields()
		i := slices.IndexFunc(fs, e.focusable)
		if i < 0 {
			return m, nil
		}
		e.tab = entryTabOf(fs[i])
		return m, e.focusField(fs[i])
	}
	if err != nil {
		e.err = err
		return m, nil
	}
	e.errs, e.err, e.saving = nil, nil, true
	if e.editing {
		return m, updateQSOCmd(m.ctx, m.logbook, q, closeAfter)
	}
	return m, addQSOCmd(m.ctx, m.logbook, e.callbook.tagPending(q), closeAfter)
}

// updateQSOCmd returns a command that saves q over the stored QSO with its
// ID, then reads it back, so the screen has the stored copy, with its
// derived fields worked out again.
func updateQSOCmd(ctx context.Context, s logbook.Store, q logbook.QSO, closeAfter bool) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, logbookTimeout)
		defer cancel()
		if err := s.Update(ctx, q); err != nil {
			return entrySavedMsg{close: closeAfter, err: fmt.Errorf("save QSO %d with %s: %w", q.ID, q.Call, err)}
		}
		saved, err := s.Get(ctx, q.ID)
		if err != nil {
			return entrySavedMsg{close: closeAfter, err: fmt.Errorf("reload saved QSO %d: %w", q.ID, err)}
		}
		return entrySavedMsg{qso: saved, close: closeAfter}
	}
}

// addQSOCmd returns a command that adds q to the logbook.
func addQSOCmd(ctx context.Context, s logbook.Store, q logbook.QSO, closeAfter bool) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, logbookTimeout)
		defer cancel()
		saved, err := s.Add(ctx, q)
		if err != nil {
			return entrySavedMsg{close: closeAfter, err: fmt.Errorf("save QSO with %s: %w", q.Call, err)}
		}
		return entrySavedMsg{qso: saved, close: closeAfter}
	}
}

// applySaved reloads the index on the saved QSO and clears the form for the
// next QSO, keeping the values that carry over, or closes the screen. An
// edited QSO stays in the form as saved instead, and the pager shows it. A
// failed save keeps the form as it is.
func (m Model) applySaved(msg entrySavedMsg) (Model, tea.Cmd) {
	e := &m.entry
	e.saving = false
	if msg.err != nil {
		e.err = msg.err
		return m, nil
	}
	saved := "Saved QSO with " + msg.qso.Call + "."
	if e.editing {
		saved = "Updated QSO with " + msg.qso.Call + "."
	}
	for _, t := range msg.qso.Tags {
		if !slices.ContainsFunc(e.tags, func(s string) bool { return strings.EqualFold(s, t) }) {
			e.tags = append(e.tags, t)
		}
	}
	// The saved QSO is now an earlier QSO with its call.
	e.worked = workedBefore{}
	m.idx.restart()
	reload := loadIndexCmd(m.ctx, m.logbook, m.idx.gen, m.idx.limit.expr, m.idx.sort, msg.qso.ID, m.idx.cursor, m.idx.wantsTags())
	if e.editing && m.pager.open {
		// The pager shows the saved QSO, as stored, rather than the copy it
		// fetched before.
		m.pager.fetched, m.pager.pending, m.pager.qso, m.pager.err = msg.qso.ID, 0, msg.qso, nil
	}
	if msg.close {
		m = m.closeEntry()
		m.idx.msg = saved
		return m, reload
	}
	if e.editing {
		// The form stays on the QSO, now as saved.
		e.orig = msg.qso
		e.setForm(qsoentry.Load(msg.qso))
		e.base = e.form()
		e.msg = saved
		return m, reload
	}
	form := e.form()
	next := form.Carry()
	if !e.live {
		// A batch from a paper log is often logged at one time, so the time
		// on stays for the next QSO. In live mode the clock sets it.
		next[qsoentry.TimeOn] = form[qsoentry.TimeOn]
	}
	e.setForm(next)
	e.base = next
	e.defaultDate()
	e.msg = saved
	e.tab = entryTabQSO
	if e.live {
		// The next QSO's clock starts now.
		e.onLocked = false
		e.tickClock(m.now())
	}
	return m, tea.Batch(e.focusField(qsoentry.Call), reload)
}
