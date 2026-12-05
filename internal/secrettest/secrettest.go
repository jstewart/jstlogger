// Package secrettest helps tests check that credentials stay out of logs,
// errors and command output. Only tests import it.
package secrettest

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Password is a sentinel password with characters that URL encoding
// changes, so that a leak is caught in encoded form as well as raw.
const Password = "s3cr&t;p@ss word"

// AssertNotLeaked asserts that s holds none of secrets, whether raw,
// query-escaped or path-escaped: the forms a request URL could carry a
// secret in.
func AssertNotLeaked(t testing.TB, s string, secrets ...string) {
	t.Helper()
	for _, secret := range secrets {
		for _, form := range []string{secret, url.QueryEscape(secret), url.PathEscape(secret)} {
			assert.NotContains(t, s, form)
		}
	}
}
