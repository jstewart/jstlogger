package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestEnsureKeys(t *testing.T) {
	tests := []struct {
		name  string
		m     map[string]int
		names map[string]any
		want  map[string]int
	}{
		{"no tables leaves a nil map nil", nil, nil, nil},
		{"no tables leaves a map alone", map[string]int{"a": 1}, map[string]any{}, map[string]int{"a": 1}},
		{"an empty table is added to a nil map", nil, map[string]any{"home": map[string]any{}}, map[string]int{"home": 0}},
		{
			"a table already decoded keeps its value",
			map[string]int{"home": 7},
			map[string]any{"home": map[string]any{"x": 1}, "away": map[string]any{}},
			map[string]int{"home": 7, "away": 0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := tt.m
			ensureKeys(&m, tt.names)
			assert.Equal(t, tt.want, m)
		})
	}
}
