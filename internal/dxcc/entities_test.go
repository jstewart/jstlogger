package dxcc

import (
	"os"
	"regexp"
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEntityName(t *testing.T) {
	tests := []struct {
		name   string
		code   int
		want   string
		wantOK bool
	}{
		{"current", 291, "UNITED STATES OF AMERICA", true},
		{"first", 1, "CANADA", true},
		{"last", 522, "REPUBLIC OF KOSOVO", true},
		{"name with comma", 255, "ST. MAARTEN, SABA, ST. EUSTATIUS", true},
		{"deleted", 2, "ABU AIL IS.", true},
		{"no entity", 0, "", false},
		{"unknown", 999, "", false},
		{"negative", -1, "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := EntityName(tt.code)
			assert.Equal(t, tt.wantOK, ok)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestEntityNamesComplete(t *testing.T) {
	for code, name := range entityNames {
		assert.NotEmpty(t, name, "code %d", code)
		assert.NotZero(t, code)
	}
	assert.Len(t, entityNames, 402)
}

func TestDeleted(t *testing.T) {
	tests := []struct {
		name string
		code int
		want bool
	}{
		{"current", 291, false},
		{"first deleted", 2, true},
		{"st maarten saba st eustatius", 255, true},
		{"last deleted", 493, true},
		{"no entity", 0, false},
		{"unknown", 999, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Deleted(tt.code))
		})
	}
}

func TestCurrentEntities(t *testing.T) {
	codes := CurrentEntities()
	// ARRL's DXCC list has 340 current entities and 62 deleted ones.
	assert.Len(t, codes, 340)
	assert.True(t, slices.IsSorted(codes))
	for _, c := range codes {
		assert.False(t, Deleted(c), "code %d", c)
		_, ok := EntityName(c)
		assert.True(t, ok, "code %d", c)
	}
}

// TestDeletedMatchesComments checks that deleted lists exactly the codes
// entityNames marks "// deleted".
func TestDeletedMatchesComments(t *testing.T) {
	src, err := os.ReadFile("entities.go")
	require.NoError(t, err)
	re := regexp.MustCompile(`(?m)^\s*(\d+):.*// deleted$`)
	marked := map[int]bool{}
	for _, m := range re.FindAllStringSubmatch(string(src), -1) {
		code, err := strconv.Atoi(m[1])
		require.NoError(t, err)
		marked[code] = true
	}
	assert.Equal(t, marked, deleted)
}
