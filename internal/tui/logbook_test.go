package tui

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/jstewart/jstlogger/internal/logbook"
)

// fakeLogbook is a logbook.Store whose methods are never called.
type fakeLogbook struct {
	logbook.Store
}

func TestWithLogbook(t *testing.T) {
	s := &fakeLogbook{}

	m := New(t.Context(), WithLogbook(s))

	assert.Same(t, s, m.logbook)
}

func TestNewWithoutLogbook(t *testing.T) {
	assert.Nil(t, New(t.Context()).logbook)
}
