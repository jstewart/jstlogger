package tui

import (
	"context"
	"fmt"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jstewart/jstlogger/internal/callsign"
)

// EQSLLookup reports whether a callsign is an eQSL Authenticity Guaranteed
// member.
type EQSLLookup interface {
	// IsAG reports whether call is an AG member.
	IsAG(ctx context.Context, call string) (bool, error)
}

// WithEQSL shows, on the pager's QSO tab, whether the QSO's callsign is an
// eQSL Authenticity Guaranteed member, as looked up in l.
func WithEQSL(l EQSLLookup) Option {
	return func(m *Model) {
		m.eqsl = l
	}
}

// EQSLSynced reports that a background sync of the eQSL AG member list
// finished. Err is nil when it succeeded.
type EQSLSynced struct {
	Err error
}

// eqslCache is the pager's eQSL lookup for one base callsign: whether it
// is an AG member.
type eqslCache = lookupCache[bool]

// eqslLookupMsg carries the result of an eQSL lookup for the pager.
type eqslLookupMsg lookupMsg[bool]

// eqslLookupCmd returns a command that looks up the base callsign call in
// l.
func eqslLookupCmd(ctx context.Context, l EQSLLookup, call string) tea.Cmd {
	return lookupCmd(ctx, call, "eQSL", l.IsAG, func(r lookupMsg[bool]) eqslLookupMsg {
		return eqslLookupMsg(r)
	})
}

// fetchEQSL returns a command looking up the base callsign of the QSO under
// the index cursor, unless it has been looked up or is being looked up.
func (m *Model) fetchEQSL() tea.Cmd {
	q, ok := m.idx.current()
	if !m.pager.open || m.eqsl == nil || !ok {
		return nil
	}
	base := callsign.Base(q.Call)
	if !m.pager.eqsl.want(base) {
		return nil
	}
	return eqslLookupCmd(m.ctx, m.eqsl, base)
}

// applyEQSL keeps an eQSL lookup for the pager. A lookup for a callsign the
// cursor has moved off, or one landing after the pager closed, is dropped.
// It reports whether the lookup was kept.
func (p *pager) applyEQSL(msg eqslLookupMsg, current string) bool {
	return p.eqsl.apply(lookupMsg[bool](msg), p.open, current)
}

// applyEQSLSynced records the outcome of an eQSL sync. A successful sync
// forgets the pager's lookup, so the QSO shown is looked up again.
func (m *Model) applyEQSLSynced(msg EQSLSynced) {
	if msg.Err != nil {
		m.eqslErr = fmt.Errorf("eQSL sync failed: %w", msg.Err)
		return
	}
	m.eqslErr = nil
	m.pager.eqsl = eqslCache{}
}

// eqslStatus is what the QSO tab shows of a callsign's eQSL AG membership.
type eqslStatus struct {
	// enabled reports whether an eQSL lookup is configured; without one
	// the QSO tab has no eQSL AG row.
	enabled bool
	// loaded reports whether the lookup succeeded; ag is its result.
	loaded bool
	ag     bool
	// failed reports whether the lookup failed.
	failed bool
}

// eqslStatus returns the eQSL AG status of the QSO with call, from the
// pager's lookup. It does no I/O.
func (m Model) eqslStatus(call string) eqslStatus {
	if m.eqsl == nil {
		return eqslStatus{}
	}
	c := m.pager.eqsl
	s := eqslStatus{enabled: true}
	if base := callsign.Base(call); base == "" || c.call != base {
		return s
	}
	if c.err != nil {
		s.failed = true
		return s
	}
	s.loaded, s.ag = true, c.val
	return s
}

// badgeStyle returns the style of the [E] badge: bright for an AG member,
// dimmed for a callsign known not to be one, and as without a lookup while
// membership is not known.
func (s eqslStatus) badgeStyle(st styles) lipgloss.Style {
	switch {
	case !s.loaded:
		return st.eQSL
	case s.ag:
		return st.eQSLAG
	default:
		return st.eQSLNotAG
	}
}

// text describes the callsign's AG membership, or "" while it is not known
// or the callsign is not a member.
func (s eqslStatus) text() string {
	switch {
	case s.failed:
		return "lookup failed"
	case s.loaded && s.ag:
		return "yes"
	default:
		return ""
	}
}
