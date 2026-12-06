// Package testenv points the standard library's temporary and home
// directories at a test's own directories, on every operating system.
// Only tests import it.
package testenv

import "testing"

// SetTempDir makes os.TempDir return dir for the rest of the test. Unix
// reads $TMPDIR and Windows reads %TMP%, then %TEMP%, so all three are set.
func SetTempDir(t testing.TB, dir string) {
	t.Helper()
	for _, key := range []string{"TMPDIR", "TMP", "TEMP"} {
		t.Setenv(key, dir)
	}
}

// SetHome makes os.UserHomeDir return dir for the rest of the test. Unix
// reads $HOME and Windows reads %USERPROFILE%, so both are set.
func SetHome(t testing.TB, dir string) {
	t.Helper()
	for _, key := range []string{"HOME", "USERPROFILE"} {
		t.Setenv(key, dir)
	}
}
