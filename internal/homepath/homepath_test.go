package homepath

import (
	"errors"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExpand(t *testing.T) {
	home := filepath.FromSlash("/home/me")
	// A backslash after ~ is a separator only on Windows; elsewhere it is
	// part of a file name, and the path is left alone.
	backslash := `~\marked.adi`
	if runtime.GOOS == "windows" {
		backslash = filepath.Join(home, "marked.adi")
	}
	tests := []struct {
		name     string
		path     string
		want     string
		wantHome bool
	}{
		{name: "bare tilde", path: "~", want: home, wantHome: true},
		{name: "tilde slash", path: "~/marked.adi", want: filepath.Join(home, "marked.adi"), wantHome: true},
		{name: "tilde slash nested", path: "~/a/b.adi", want: filepath.Join(home, "a", "b.adi"), wantHome: true},
		{name: "tilde backslash", path: `~\marked.adi`, want: backslash, wantHome: runtime.GOOS == "windows"},
		{name: "other user", path: "~user/x", want: "~user/x"},
		{name: "tilde in middle", path: "x/~/y", want: "x/~/y"},
		{name: "empty", path: "", want: ""},
		{name: "absolute", path: "/tmp/x.adi", want: "/tmp/x.adi"},
		{name: "relative", path: "x.adi", want: "x.adi"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			got, err := Expand(tt.path, func() (string, error) {
				called = true
				return home, nil
			})
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, tt.wantHome, called, "home called")
		})
	}
}

func TestExpandHomeError(t *testing.T) {
	errNoHome := errors.New("no home")
	_, err := Expand("~/marked.adi", func() (string, error) { return "", errNoHome })
	require.ErrorIs(t, err, errNoHome)
	assert.Contains(t, err.Error(), "~/marked.adi")
}

func TestExpandEmptyHome(t *testing.T) {
	_, err := Expand("~/marked.adi", func() (string, error) { return "", nil })
	require.Error(t, err)
	assert.Contains(t, err.Error(), "~/marked.adi")
}
