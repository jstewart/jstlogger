package secrettest

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

// recorder is a testing.TB that records whether an assertion failed.
type recorder struct {
	testing.TB
	failed bool
}

func (r *recorder) Errorf(string, ...any) { r.failed = true }

func TestAssertNotLeaked(t *testing.T) {
	tests := []struct {
		name   string
		s      string
		leaked bool
	}{
		{"absent", "lookup failed: connection refused", false},
		{"raw", "password=" + Password, true},
		{"query-escaped", "p=" + url.QueryEscape(Password), true},
		{"path-escaped", "/" + url.PathEscape(Password), true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			r := &recorder{TB: t}
			AssertNotLeaked(r, tt.s, Password)
			assert.Equal(t, tt.leaked, r.failed)
		})
	}
}
