package tui

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLookupCacheWant(t *testing.T) {
	var c lookupCache[bool]

	assert.False(t, c.want(""), "a call without a base callsign is not looked up")
	require.True(t, c.want("W1AW"))
	assert.Equal(t, "W1AW", c.pending, "want marks the call pending")
	assert.False(t, c.want("W1AW"), "a call being looked up is not looked up again")

	require.True(t, c.apply(lookupMsg[bool]{call: "W1AW", val: true}, true, "W1AW"))
	assert.Empty(t, c.pending)
	assert.False(t, c.want("W1AW"), "a call looked up is not looked up again")
	assert.True(t, c.want("K1ABC"), "another call is")
}

func TestLookupCacheApply(t *testing.T) {
	errLookup := errors.New("lookup failed")
	tests := []struct {
		name    string
		open    bool
		current string
		msg     lookupMsg[bool]
		kept    bool
	}{
		{"current call on an open screen", true, "W1AW", lookupMsg[bool]{call: "W1AW", val: true}, true},
		{"a failed lookup is kept too", true, "W1AW", lookupMsg[bool]{call: "W1AW", err: errLookup}, true},
		{"the cursor moved on", true, "K1ABC", lookupMsg[bool]{call: "W1AW", val: true}, false},
		{"the screen closed", false, "W1AW", lookupMsg[bool]{call: "W1AW", val: true}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := lookupCache[bool]{pending: "W1AW"}

			assert.Equal(t, tt.kept, c.apply(tt.msg, tt.open, tt.current))

			assert.Empty(t, c.pending, "the reply ends the lookup under way either way")
			if !tt.kept {
				assert.Equal(t, lookupCache[bool]{}, c)
				return
			}
			assert.Equal(t, lookupCache[bool]{call: tt.msg.call, val: tt.msg.val, err: tt.msg.err}, c)
		})
	}
}

func TestLookupCacheApplyKeepsOtherPending(t *testing.T) {
	c := lookupCache[bool]{pending: "K1ABC"}

	c.apply(lookupMsg[bool]{call: "W1AW"}, true, "W1AW")

	assert.Equal(t, "K1ABC", c.pending, "a reply for another call leaves the lookup under way")
}

func TestLookupCmd(t *testing.T) {
	type tagged lookupMsg[int]
	errLookup := errors.New("unreachable")
	look := func(_ context.Context, call string) (int, error) {
		if call == "BAD" {
			return 0, errLookup
		}
		return len(call), nil
	}
	tag := func(r lookupMsg[int]) tagged { return tagged(r) }

	got := lookupCmd(t.Context(), "W1AW", "the test service", look, tag)()
	assert.Equal(t, tagged{call: "W1AW", val: 4}, got)

	got = lookupCmd(t.Context(), "BAD", "the test service", look, tag)()
	msg, ok := got.(tagged)
	require.True(t, ok, "got %T, want the tagged message", got)
	assert.ErrorIs(t, msg.err, errLookup)
	assert.EqualError(t, msg.err, "look up BAD on the test service: unreachable")
}
