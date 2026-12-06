package testenv

import (
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSetTempDir(t *testing.T) {
	dir := t.TempDir()
	SetTempDir(t, dir)
	assert.Equal(t, dir, os.TempDir())
}

func TestSetHome(t *testing.T) {
	dir := t.TempDir()
	SetHome(t, dir)
	home, err := os.UserHomeDir()
	require.NoError(t, err)
	assert.Equal(t, dir, home)
}
