package tui

import (
	"context"
	"fmt"

	tea "charm.land/bubbletea/v2"
)

// lookupMsg carries the result of looking up one base callsign: val, or
// the error looking it up.
type lookupMsg[T any] struct {
	call string
	val  T
	err  error
}

// lookupCache holds a screen's lookup of one base callsign, such as the
// pager's LoTW lookup of the QSO shown. call is the base callsign that val
// and err are for; pending is the base callsign being looked up.
type lookupCache[T any] struct {
	call    string
	pending string
	val     T
	err     error
}

// want reports whether base needs looking up: it is a base callsign, and
// is neither looked up nor being looked up. When it does, want marks it as
// being looked up.
func (c *lookupCache[T]) want(base string) bool {
	if base == "" || base == c.call || base == c.pending {
		return false
	}
	c.pending = base
	return true
}

// apply keeps a lookup for the base callsign current, shown on a screen
// that is open. A lookup for another callsign, or one landing after the
// screen closed, is dropped. It reports whether the lookup was kept.
func (c *lookupCache[T]) apply(msg lookupMsg[T], open bool, current string) bool {
	if msg.call == c.pending {
		c.pending = ""
	}
	if !open || msg.call != current {
		return false
	}
	c.call, c.val, c.err = msg.call, msg.val, msg.err
	return true
}

// lookupCmd returns a command that looks up the base callsign call with
// look, bounded by logbookTimeout, and reports the result as the message
// tag makes of it. service names what look asks in the error.
func lookupCmd[T, M any](ctx context.Context, call, service string, look func(context.Context, string) (T, error), tag func(lookupMsg[T]) M) tea.Cmd {
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(ctx, logbookTimeout)
		defer cancel()
		val, err := look(ctx, call)
		if err != nil {
			err = fmt.Errorf("look up %s on %s: %w", call, service, err)
		}
		return tag(lookupMsg[T]{call: call, val: val, err: err})
	}
}
