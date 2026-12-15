package tui

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCount(t *testing.T) {
	tests := []struct {
		n    int
		noun string
		want string
	}{
		{0, "QSO", "0 QSOs"},
		{1, "QSO", "1 QSO"},
		{2, "QSO", "2 QSOs"},
		{1234, "QSO", "1,234 QSOs"},
		{1, "marked QSO", "1 marked QSO"},
		{450, "pending QSO", "450 pending QSOs"},
		{3, "earlier QSO", "3 earlier QSOs"},
		{1, "duplicate", "1 duplicate"},
		{2, "line", "2 lines"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, count(tt.n, tt.noun), "count(%d, %q)", tt.n, tt.noun)
	}
}
