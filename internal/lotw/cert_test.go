package lotw

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadCert(t *testing.T) {
	path := writeP12(t, t.TempDir(), "w1aw.p12", defaultSpec("w1aw"), "", 0o600)
	c, err := LoadCert(path)
	require.NoError(t, err)
	assert.Equal(t, "W1AW", c.Callsign)
	assert.Equal(t, 291, c.DXCC)
	assert.Equal(t, utc(2020, 1, 1, 0, 0, 0), c.QSONotBefore)
	assert.Equal(t, utc(2030, 12, 31, 0, 0, 0), c.QSONotAfter)
	assert.Equal(t, utc(2024, 1, 1, 0, 0, 0), c.NotBefore)
	assert.Equal(t, utc(2027, 1, 1, 0, 0, 0), c.NotAfter)
	assert.Equal(t, path, c.Path)
	require.NotNil(t, c.X509)
	require.NotNil(t, c.Key)
	assert.True(t, testKey().PublicKey.Equal(c.Key.Public()))
}

func TestLoadCertDERWrappedExtensions(t *testing.T) {
	spec := defaultSpec("W1AW")
	spec.wrapDER = true
	c := testCert(t, spec)
	assert.Equal(t, 291, c.DXCC)
	assert.Equal(t, utc(2020, 1, 1, 0, 0, 0), c.QSONotBefore)
	assert.Equal(t, utc(2030, 12, 31, 0, 0, 0), c.QSONotAfter)
}

func TestLoadCertFindsLeafByKey(t *testing.T) {
	spec := defaultSpec("W1AW")
	spec.withCAInFront = true
	c := testCert(t, spec)
	assert.Equal(t, "W1AW", c.Callsign)
	assert.True(t, testKey().PublicKey.Equal(c.X509.PublicKey))
}

func TestLoadCertPassword(t *testing.T) {
	path := writeP12(t, t.TempDir(), "w1aw.p12", defaultSpec("W1AW"), "secret", 0o600)
	_, err := LoadCert(path)
	require.ErrorIs(t, err, ErrCertPassword)
	assert.Contains(t, err.Error(), path)
}

func TestLoadCertPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("permission check is skipped on Windows")
	}
	path := writeP12(t, t.TempDir(), "w1aw.p12", defaultSpec("W1AW"), "", 0o644)
	_, err := LoadCert(path)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "readable by group or others (mode 0644)")
	assert.Contains(t, err.Error(), "chmod 600")
}

func TestLoadCertErrors(t *testing.T) {
	dir := t.TempDir()
	garbage := filepath.Join(dir, "garbage.p12")
	require.NoError(t, os.WriteFile(garbage, []byte("not a p12 file"), 0o600))

	noCall := defaultSpec("W1AW")
	noCall.omitCallsign = true
	noDXCC := defaultSpec("W1AW")
	noDXCC.dxcc = ""
	badDXCC := defaultSpec("W1AW")
	badDXCC.dxcc = "abc"
	badDate := defaultSpec("W1AW")
	badDate.qsoNotBefore = "2020/01/01"

	tests := []struct {
		name string
		path string
		want string
	}{
		{"missing file", filepath.Join(dir, "missing.p12"), "missing.p12"},
		{"unreadable", garbage, "unreadable"},
		{"no callsign", writeP12(t, dir, "nocall.p12", noCall, "", 0o600), "no callsign"},
		{"no dxcc", writeP12(t, dir, "nodxcc.p12", noDXCC, "", 0o600), "DXCC"},
		{"bad dxcc", writeP12(t, dir, "baddxcc.p12", badDXCC, "", 0o600), "DXCC"},
		{"bad date", writeP12(t, dir, "baddate.p12", badDate, "", 0o600), "QSO start date"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := LoadCert(tt.path)
			require.Error(t, err)
			assert.Contains(t, err.Error(), tt.want)
			assert.NotErrorIs(t, err, ErrCertPassword)
		})
	}
}

func TestLoadCertMissingQSODates(t *testing.T) {
	spec := defaultSpec("W1AW")
	spec.qsoNotBefore = ""
	spec.qsoNotAfter = ""
	c := testCert(t, spec)
	assert.True(t, c.QSONotBefore.IsZero())
	assert.True(t, c.QSONotAfter.IsZero())
}

func TestLoadCerts(t *testing.T) {
	defaultDir := t.TempDir()
	writeP12(t, defaultDir, "a-w1aw.p12", defaultSpec("W1AW"), "", 0o600)
	writeP12(t, defaultDir, "b-k1abc.P12", defaultSpec("K1ABC"), "", 0o600)
	writeP12(t, defaultDir, "c-k1abc.p12", defaultSpec("K1ABC"), "", 0o600)
	require.NoError(t, os.WriteFile(filepath.Join(defaultDir, "notes.txt"), []byte("x"), 0o600))
	require.NoError(t, os.Mkdir(filepath.Join(defaultDir, "sub.p12"), 0o700))

	otherDir := t.TempDir()
	explicit := writeP12(t, otherDir, "mine.p12", defaultSpec("W1AW"), "", 0o600)

	t.Run("default dir only", func(t *testing.T) {
		certs, err := LoadCerts(nil, defaultDir)
		require.NoError(t, err)
		require.Len(t, certs, 3)
		assert.Equal(t, "W1AW", certs[0].Callsign)
		assert.Equal(t, "K1ABC", certs[1].Callsign)
		assert.Equal(t, "K1ABC", certs[2].Callsign)
	})

	t.Run("explicit replaces default for that call", func(t *testing.T) {
		certs, err := LoadCerts(map[string]string{"w1aw": explicit}, defaultDir)
		require.NoError(t, err)
		require.Len(t, certs, 3)
		assert.Equal(t, explicit, certs[0].Path)
		for _, c := range certs[1:] {
			assert.Equal(t, "K1ABC", c.Callsign)
		}
	})

	t.Run("missing default dir", func(t *testing.T) {
		certs, err := LoadCerts(map[string]string{"W1AW": explicit}, filepath.Join(defaultDir, "missing"))
		require.NoError(t, err)
		require.Len(t, certs, 1)
		assert.Equal(t, explicit, certs[0].Path)
	})

	t.Run("no default dir", func(t *testing.T) {
		certs, err := LoadCerts(nil, "")
		require.NoError(t, err)
		assert.Empty(t, certs)
	})

	t.Run("explicit callsign mismatch", func(t *testing.T) {
		_, err := LoadCerts(map[string]string{"K1ABC": explicit}, "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "W1AW")
	})

	t.Run("bad default dir certificate aborts", func(t *testing.T) {
		dir := t.TempDir()
		writeP12(t, dir, "locked.p12", defaultSpec("W1AW"), "secret", 0o600)
		_, err := LoadCerts(nil, dir)
		require.ErrorIs(t, err, ErrCertPassword)
	})

	t.Run("tilde expansion", func(t *testing.T) {
		home := t.TempDir()
		t.Setenv("HOME", home)
		p := writeP12(t, home, "home.p12", defaultSpec("W1AW"), "", 0o600)
		certs, err := LoadCerts(map[string]string{"W1AW": "~/home.p12"}, "")
		require.NoError(t, err)
		require.Len(t, certs, 1)
		assert.Equal(t, p, certs[0].Path)
	})
}

func TestDefaultCertDir(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/xdg")
	dir, err := DefaultCertDir()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join("/xdg", "jstlogger", "lotw"), dir)

	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/home/op")
	dir, err = DefaultCertDir()
	require.NoError(t, err)
	assert.Equal(t, filepath.Join("/home/op", ".config", "jstlogger", "lotw"), dir)
}

func TestSkipReasonString(t *testing.T) {
	assert.Equal(t, "no certificate", SkipNoCertificate.String())
	assert.Equal(t, "certificate DXCC mismatch", SkipDXCC.String())
	assert.Equal(t, "certificate expired", SkipExpired.String())
	assert.Equal(t, "outside certificate QSO dates", SkipDateRange.String())
	assert.Equal(t, "missing call, band or mode", SkipMode.String())
}

func TestSelectCert(t *testing.T) {
	mk := func(call string, dxcc int, qsoFrom, qsoTo, from, to time.Time, path string) Cert {
		return Cert{Callsign: call, DXCC: dxcc, QSONotBefore: qsoFrom, QSONotAfter: qsoTo, NotBefore: from, NotAfter: to, Path: path}
	}
	validFrom, validTo := utc(2024, 1, 1, 0, 0, 0), utc(2027, 1, 1, 0, 0, 0)
	old := mk("W1AW", 291, utc(2000, 1, 1, 0, 0, 0), utc(2019, 12, 31, 0, 0, 0), validFrom, validTo, "old")
	current := mk("W1AW", 291, utc(2020, 1, 1, 0, 0, 0), utc(2030, 12, 31, 0, 0, 0), validFrom, validTo, "current")
	expired := mk("W1AW", 291, utc(2020, 1, 1, 0, 0, 0), utc(2030, 12, 31, 0, 0, 0), utc(2020, 1, 1, 0, 0, 0), utc(2023, 1, 1, 0, 0, 0), "expired")
	notYet := mk("W1AW", 291, utc(2020, 1, 1, 0, 0, 0), utc(2030, 12, 31, 0, 0, 0), utc(2026, 6, 1, 0, 0, 0), validTo, "notyet")
	hawaii := mk("W1AW", 110, utc(2020, 1, 1, 0, 0, 0), utc(2030, 12, 31, 0, 0, 0), validFrom, validTo, "hawaii")
	open := mk("K1ABC", 291, time.Time{}, time.Time{}, validFrom, validTo, "open")
	now := utc(2026, 1, 1, 0, 0, 0)

	tests := []struct {
		name     string
		certs    []Cert
		call     string
		dxcc     int
		start    time.Time
		wantPath string
		wantSkip SkipReason
	}{
		{"match", []Cert{current}, "W1AW", 291, utc(2025, 3, 1, 12, 0, 0), "current", 0},
		{"call case", []Cert{current}, "w1aw", 291, utc(2025, 3, 1, 12, 0, 0), "current", 0},
		{"unknown dxcc", []Cert{hawaii}, "W1AW", 0, utc(2025, 3, 1, 12, 0, 0), "hawaii", 0},
		{"no certs", nil, "W1AW", 291, utc(2025, 3, 1, 12, 0, 0), "", SkipNoCertificate},
		{"other call", []Cert{current}, "K1ABC", 291, utc(2025, 3, 1, 12, 0, 0), "", SkipNoCertificate},
		{"dxcc mismatch", []Cert{hawaii}, "W1AW", 291, utc(2025, 3, 1, 12, 0, 0), "", SkipDXCC},
		{"dxcc picks matching", []Cert{hawaii, current}, "W1AW", 291, utc(2025, 3, 1, 12, 0, 0), "current", 0},
		{"expired", []Cert{expired}, "W1AW", 291, utc(2025, 3, 1, 12, 0, 0), "", SkipExpired},
		{"not yet valid", []Cert{notYet}, "W1AW", 291, utc(2025, 3, 1, 12, 0, 0), "", SkipExpired},
		{"expired skipped for valid", []Cert{expired, current}, "W1AW", 291, utc(2025, 3, 1, 12, 0, 0), "current", 0},
		{"before range", []Cert{current}, "W1AW", 291, utc(2019, 12, 31, 23, 59, 0), "", SkipDateRange},
		{"after range", []Cert{current}, "W1AW", 291, utc(2031, 1, 1, 0, 0, 0), "", SkipDateRange},
		{"last day inclusive", []Cert{current}, "W1AW", 291, utc(2030, 12, 31, 23, 59, 59), "current", 0},
		{"first day inclusive", []Cert{current}, "W1AW", 291, utc(2020, 1, 1, 0, 0, 0), "current", 0},
		{"several certs pick by date", []Cert{current, old}, "W1AW", 291, utc(2010, 5, 5, 0, 0, 0), "old", 0},
		{"several certs first wins", []Cert{current, old}, "W1AW", 291, utc(2025, 5, 5, 0, 0, 0), "current", 0},
		{"open range", []Cert{open}, "K1ABC", 291, utc(1990, 5, 5, 0, 0, 0), "open", 0},
		{"dxcc checked before expiry", []Cert{expired}, "W1AW", 110, utc(2025, 3, 1, 12, 0, 0), "", SkipDXCC},
		{"expiry checked before dates", []Cert{expired}, "W1AW", 291, utc(2010, 3, 1, 12, 0, 0), "", SkipExpired},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, skip, ok := SelectCert(tt.certs, tt.call, tt.dxcc, tt.start, now)
			if tt.wantPath == "" {
				require.False(t, ok)
				assert.Equal(t, tt.wantSkip, skip)
				return
			}
			require.True(t, ok, "skip reason %v", skip)
			assert.Equal(t, tt.wantPath, c.Path)
		})
	}
}
