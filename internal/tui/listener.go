package tui

import tea "charm.land/bubbletea/v2"

// LogbookChanged reports that background work, such as a UDP listener, or
// another program, such as the MCP server, changed the logbook.
type LogbookChanged struct{}

// refreshIndex reloads the index after a background change to the logbook,
// keeping the cursor on its QSO, without a message or a redraw. The view
// keeps its first row, so a QSO added above the cursor, such as a new one
// at the top of the newest-first index, shows up, and the cursor's row
// moves down with its QSO. While a new
// limit or sort loads, it marks the index stale instead, and the reload
// follows that load (see refreshStale). An open pager fetches its QSO
// again, as the change may be to that QSO.
func (m Model) refreshIndex() (Model, tea.Cmd) {
	if m.logbook == nil {
		return m, nil
	}
	if m.pager.open {
		m.pager.fetched, m.pager.pending = 0, 0
	}
	if m.idx.settling {
		m.idx.stale = true
		return m, nil
	}
	id := m.idx.restart()
	load := loadIndexCmd(m.ctx, m.logbook, m.idx.gen, m.idx.limit.expr, m.idx.sort, id, m.idx.cursor, m.idx.wantsTags())
	return m, func() tea.Msg {
		msg, _ := load().(indexLoadedMsg)
		msg.keepTop = true
		return msg
	}
}

// refreshStale returns cmd, along with a reload of the index when stale
// reports that the logbook changed while a new limit or sort loaded.
func (m Model) refreshStale(stale bool, cmd tea.Cmd) (Model, tea.Cmd) {
	if !stale {
		return m, cmd
	}
	m, reload := m.refreshIndex()
	return m, tea.Batch(cmd, reload)
}
