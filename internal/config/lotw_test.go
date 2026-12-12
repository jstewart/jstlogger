package config

import (
	"path/filepath"
	"runtime"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoTWConfigured(t *testing.T) {
	tests := []struct {
		name string
		lotw LoTW
		want bool
	}{
		{name: "empty", lotw: LoTW{}},
		{name: "password only", lotw: LoTW{Password: "secret"}},
		{name: "username", lotw: LoTW{Username: "W1AW"}, want: true},
		{name: "certificate", lotw: LoTW{Certificates: map[string]string{"W1AW": "/a.p12"}}, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.lotw.Configured())
		})
	}
}

func TestLoTWCertificatePaths(t *testing.T) {
	// A backslash after ~ is a separator only on Windows.
	backslash := `~\N1BS.p12`
	if runtime.GOOS == "windows" {
		backslash = filepath.FromSlash("/home/me/N1BS.p12")
	}
	l := LoTW{Certificates: map[string]string{
		" w1aw ":  "~/.config/jstlogger/lotw/W1AW.p12",
		"w1aw/4":  "/path/to/W1AW-4.p12",
		"K7ABC":   "relative/K7ABC.p12",
		"N0CALL":  "~other/N0CALL.p12",
		"VE3ABC":  "~",
		"KC1XYZ":  "",
		"N1BS":    `~\N1BS.p12`,
		"AA1AA/M": "~/AA1AA.p12",
	}}
	got, err := l.CertificatePaths(fakeEnv(map[string]string{"HOME": "/home/me"}))
	require.NoError(t, err)
	assert.Equal(t, map[string]string{
		"W1AW":    filepath.FromSlash("/home/me/.config/jstlogger/lotw/W1AW.p12"),
		"W1AW/4":  "/path/to/W1AW-4.p12",
		"K7ABC":   "relative/K7ABC.p12",
		"N0CALL":  "~other/N0CALL.p12",
		"VE3ABC":  filepath.FromSlash("/home/me"),
		"KC1XYZ":  "",
		"N1BS":    backslash,
		"AA1AA/M": filepath.FromSlash("/home/me/AA1AA.p12"),
	}, got)
}

func TestLoTWCertificatePathsUserProfile(t *testing.T) {
	l := LoTW{Certificates: map[string]string{"W1AW": "~/W1AW.p12"}}
	got, err := l.CertificatePaths(fakeEnv(map[string]string{"USERPROFILE": "/users/me"}))
	require.NoError(t, err)
	assert.Equal(t, map[string]string{"W1AW": filepath.FromSlash("/users/me/W1AW.p12")}, got)
}

func TestLoTWCertificatePathsEmpty(t *testing.T) {
	got, err := LoTW{}.CertificatePaths(fakeEnv(nil))
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestLoTWCertificatePathsNoHome(t *testing.T) {
	l := LoTW{Certificates: map[string]string{"W1AW": "~/W1AW.p12"}}
	_, err := l.CertificatePaths(fakeEnv(nil))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "~/W1AW.p12")
}
