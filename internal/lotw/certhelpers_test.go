package lotw

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/asn1"
	"math/big"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
	pkcs12 "software.sslmate.com/src/go-pkcs12"
)

// testKey returns an RSA key shared by every test, because generating one
// is slow.
var testKey = sync.OnceValue(func() *rsa.PrivateKey {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		panic(err)
	}
	return key
})

// testCertSpec describes a test LoTW certificate.
type testCertSpec struct {
	call          string
	dxcc          string // plain ASCII decimal; "" omits the extension
	qsoNotBefore  string // plain ASCII YYYY-MM-DD; "" omits the extension
	qsoNotAfter   string // plain ASCII YYYY-MM-DD; "" omits the extension
	notBefore     time.Time
	notAfter      time.Time
	wrapDER       bool // DER-wrap the extension values as IA5String
	omitCallsign  bool
	withCAInFront bool // put an unrelated CA certificate before the leaf
}

// defaultSpec returns a valid spec for call with DXCC 291.
func defaultSpec(call string) testCertSpec {
	return testCertSpec{
		call:         call,
		dxcc:         "291",
		qsoNotBefore: "2020-01-01",
		qsoNotAfter:  "2030-12-31",
		notBefore:    utc(2024, 1, 1, 0, 0, 0),
		notAfter:     utc(2027, 1, 1, 0, 0, 0),
	}
}

// extValue returns the bytes stored as an extension value.
func (s testCertSpec) extValue(t *testing.T, v string) []byte {
	t.Helper()
	if !s.wrapDER {
		return []byte(v)
	}
	b, err := asn1.MarshalWithParams(v, "ia5")
	require.NoError(t, err)
	return b
}

// buildX509 creates a self-signed certificate for spec with testKey.
func buildX509(t *testing.T, spec testCertSpec, key *rsa.PrivateKey) *x509.Certificate {
	t.Helper()
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: "Test Operator"},
		NotBefore:    spec.notBefore,
		NotAfter:     spec.notAfter,
	}
	if !spec.omitCallsign {
		tmpl.Subject.ExtraNames = []pkix.AttributeTypeAndValue{{Type: oidCallsign, Value: spec.call}}
	}
	add := func(id asn1.ObjectIdentifier, v string) {
		if v != "" {
			tmpl.ExtraExtensions = append(tmpl.ExtraExtensions, pkix.Extension{Id: id, Value: spec.extValue(t, v)})
		}
	}
	add(oidQSONotBefore, spec.qsoNotBefore)
	add(oidQSONotAfter, spec.qsoNotAfter)
	add(oidDXCC, spec.dxcc)
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	require.NoError(t, err)
	c, err := x509.ParseCertificate(der)
	require.NoError(t, err)
	return c
}

// encodeP12 builds a .p12 for spec, protected by password when it is not
// empty.
func encodeP12(t *testing.T, spec testCertSpec, password string) []byte {
	t.Helper()
	key := testKey()
	leaf := buildX509(t, spec, key)
	var data []byte
	var err error
	switch {
	case spec.withCAInFront:
		// Encode with the CA as the "leaf" and the real leaf in the chain,
		// so the loader must find the leaf by its public key.
		caKey, kerr := rsa.GenerateKey(rand.Reader, 2048)
		require.NoError(t, kerr)
		ca := buildX509(t, testCertSpec{call: "CA", notBefore: spec.notBefore, notAfter: spec.notAfter, omitCallsign: true}, caKey)
		data, err = pkcs12.Passwordless.Encode(key, ca, []*x509.Certificate{leaf}, "")
	case password == "":
		data, err = pkcs12.Passwordless.Encode(key, leaf, nil, "")
	default:
		data, err = pkcs12.Modern.Encode(key, leaf, nil, password)
	}
	require.NoError(t, err)
	return data
}

// writeP12 writes a .p12 for spec into dir with the given name and mode and
// returns its path.
func writeP12(t *testing.T, dir, name string, spec testCertSpec, password string, mode os.FileMode) string {
	t.Helper()
	path := filepath.Join(dir, name)
	require.NoError(t, os.WriteFile(path, encodeP12(t, spec, password), mode))
	require.NoError(t, os.Chmod(path, mode))
	return path
}

// testCert returns a loaded Cert for spec.
func testCert(t *testing.T, spec testCertSpec) Cert {
	t.Helper()
	c, err := LoadCert(writeP12(t, t.TempDir(), "c.p12", spec, "", 0o600))
	require.NoError(t, err)
	return c
}
