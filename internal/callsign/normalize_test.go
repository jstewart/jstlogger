package callsign

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNormalize(t *testing.T) {
	tests := []struct{ in, want string }{
		{"w1aw", "W1AW"},
		{"  vp2e/w1aw \t", "VP2E/W1AW"},
		{"W1AW", "W1AW"},
		{"   ", ""},
		{"", ""},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, Normalize(tt.in), "Normalize(%q)", tt.in)
	}
}

func TestIsLetter(t *testing.T) {
	for _, b := range []byte("AZaz") {
		assert.True(t, IsLetter(b), "%q", b)
	}
	for _, b := range []byte{'0', '9', '/', ',', ' ', '@', '[', '`', '{', 0xC3} {
		assert.False(t, IsLetter(b), "%q", b)
	}
}
