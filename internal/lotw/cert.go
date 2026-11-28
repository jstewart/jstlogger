package lotw

import (
	"crypto"
	"crypto/rsa"
	"crypto/x509"
	"encoding/asn1"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	pkcs12 "software.sslmate.com/src/go-pkcs12"
)

// ARRL object identifiers in LoTW certificates.
var (
	// oidCallsign is the subject attribute holding the callsign.
	oidCallsign = asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 12348, 1, 1}
	// oidQSONotBefore is the extension holding the first QSO date.
	oidQSONotBefore = asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 12348, 1, 2}
	// oidQSONotAfter is the extension holding the last QSO date.
	oidQSONotAfter = asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 12348, 1, 3}
	// oidDXCC is the extension holding the DXCC entity number.
	oidDXCC = asn1.ObjectIdentifier{1, 3, 6, 1, 4, 1, 12348, 1, 4}
)

// ErrCertPassword reports a certificate file protected by a password.
var ErrCertPassword = errors.New("certificate is password-protected; export it from TQSL without a password")

// Cert is a LoTW callsign certificate and its private key, loaded from a
// .p12 file exported from TQSL.
type Cert struct {
	// Callsign is the upper-case callsign the certificate was issued for.
	Callsign string
	// DXCC is the DXCC entity number the certificate was issued for.
	DXCC int
	// QSONotBefore is the first day (midnight UTC) on which QSOs signed
	// with the certificate may have been made. Zero means no lower limit.
	QSONotBefore time.Time
	// QSONotAfter is the last day (midnight UTC) on which QSOs signed with
	// the certificate may have been made. QSOs made at any time on that day
	// are allowed. Zero means no upper limit.
	QSONotAfter time.Time
	// NotBefore is when the certificate becomes valid for signing.
	NotBefore time.Time
	// NotAfter is when the certificate expires.
	NotAfter time.Time
	// Path is the file the certificate was loaded from.
	Path string
	// X509 is the parsed certificate.
	X509 *x509.Certificate
	// Key is the RSA private key that matches the certificate.
	Key crypto.Signer
}

// LoadCert reads a LoTW certificate from a .p12 file that has no password.
// On systems other than Windows it refuses a file that group or others can
// read, because the file holds a private key. A password-protected file
// returns an error wrapping ErrCertPassword.
func LoadCert(path string) (Cert, error) {
	info, err := os.Stat(path)
	if err != nil {
		return Cert{}, fmt.Errorf("lotw: certificate: %w", err)
	}
	if perm := info.Mode().Perm(); runtime.GOOS != "windows" && perm&0o077 != 0 {
		return Cert{}, fmt.Errorf("lotw: certificate %s is readable by group or others (mode %04o); run chmod 600 on it", path, perm)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return Cert{}, fmt.Errorf("lotw: certificate: %w", err)
	}
	c, err := decodeCert(data)
	if err != nil {
		return Cert{}, fmt.Errorf("lotw: certificate %s: %w", path, err)
	}
	c.Path = path
	return c, nil
}

// decodeCert decodes the contents of a .p12 file.
func decodeCert(data []byte) (Cert, error) {
	key, leaf, chain, err := pkcs12.DecodeChain(data, "")
	if errors.Is(err, pkcs12.ErrIncorrectPassword) {
		return Cert{}, ErrCertPassword
	}
	if err != nil {
		return Cert{}, fmt.Errorf("unreadable: %w", err)
	}
	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return Cert{}, errors.New("private key is not an RSA key")
	}
	// TQSL exports the CA chain too, so find the certificate that belongs
	// to the key rather than trusting the order.
	var cert *x509.Certificate
	for _, c := range append([]*x509.Certificate{leaf}, chain...) {
		if c != nil && rsaKey.PublicKey.Equal(c.PublicKey) {
			cert = c
			break
		}
	}
	if cert == nil {
		return Cert{}, errors.New("no certificate matches the private key")
	}

	out := Cert{X509: cert, Key: rsaKey, NotBefore: cert.NotBefore, NotAfter: cert.NotAfter}
	for _, n := range cert.Subject.Names {
		if s, ok := n.Value.(string); ok && n.Type.Equal(oidCallsign) {
			out.Callsign = strings.ToUpper(strings.TrimSpace(s))
		}
	}
	if out.Callsign == "" {
		return Cert{}, errors.New("no callsign in the certificate; is it a LoTW certificate?")
	}
	dxcc, ok := extension(cert, oidDXCC)
	if !ok {
		return Cert{}, errors.New("no DXCC entity in the certificate")
	}
	if out.DXCC, err = strconv.Atoi(dxcc); err != nil || out.DXCC < 0 {
		return Cert{}, fmt.Errorf("invalid DXCC entity %q in the certificate", dxcc)
	}
	if out.QSONotBefore, err = extensionDate(cert, oidQSONotBefore); err != nil {
		return Cert{}, fmt.Errorf("QSO start date: %w", err)
	}
	if out.QSONotAfter, err = extensionDate(cert, oidQSONotAfter); err != nil {
		return Cert{}, fmt.Errorf("QSO end date: %w", err)
	}
	return out, nil
}

// extension returns the text of the extension with the given ID. ARRL
// stores the text as plain ASCII bytes. A value wrapped in a DER string is
// unwrapped.
func extension(cert *x509.Certificate, id asn1.ObjectIdentifier) (string, bool) {
	for _, e := range cert.Extensions {
		if !e.Id.Equal(id) {
			continue
		}
		var rv asn1.RawValue
		rest, err := asn1.Unmarshal(e.Value, &rv)
		if err == nil && len(rest) == 0 && rv.Class == asn1.ClassUniversal &&
			slices.Contains([]int{asn1.TagIA5String, asn1.TagUTF8String, asn1.TagPrintableString}, rv.Tag) {
			return strings.TrimSpace(string(rv.Bytes)), true
		}
		return strings.TrimSpace(string(e.Value)), true
	}
	return "", false
}

// extensionDate returns the YYYY-MM-DD date in the extension with the
// given ID as midnight UTC, or the zero time when the extension is absent.
func extensionDate(cert *x509.Certificate, id asn1.ObjectIdentifier) (time.Time, error) {
	v, ok := extension(cert, id)
	if !ok {
		return time.Time{}, nil
	}
	t, err := time.Parse(time.DateOnly, v)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q in the certificate", v)
	}
	return t, nil
}

// DefaultCertDir returns the directory searched for .p12 files:
// $XDG_CONFIG_HOME/jstlogger/lotw, or $HOME/.config/jstlogger/lotw when
// XDG_CONFIG_HOME is not set.
func DefaultCertDir() (string, error) {
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		return filepath.Join(dir, "jstlogger", "lotw"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("lotw: certificate directory: %w", err)
	}
	return filepath.Join(home, ".config", "jstlogger", "lotw"), nil
}

// LoadCerts loads the certificates named in explicit, a map from callsign
// to .p12 path, and every .p12 file in defaultDir. A leading ~ in an
// explicit path is the home directory. An explicit certificate must be for
// the callsign it is listed under, and replaces the default-directory
// certificates for that callsign. A missing or empty defaultDir is not an
// error, but any certificate that fails to load is. Explicit certificates
// come first, ordered by callsign, then the others in file name order.
func LoadCerts(explicit map[string]string, defaultDir string) ([]Cert, error) {
	var certs []Cert
	replaced := map[string]bool{}
	calls := make([]string, 0, len(explicit))
	for call := range explicit {
		calls = append(calls, call)
	}
	slices.Sort(calls)
	for _, call := range calls {
		path, err := expandHome(explicit[call])
		if err != nil {
			return nil, err
		}
		c, err := LoadCert(path)
		if err != nil {
			return nil, err
		}
		want := strings.ToUpper(strings.TrimSpace(call))
		if c.Callsign != want {
			return nil, fmt.Errorf("lotw: certificate %s is for %s, not %s", path, c.Callsign, want)
		}
		replaced[want] = true
		certs = append(certs, c)
	}

	if defaultDir == "" {
		return certs, nil
	}
	entries, err := os.ReadDir(defaultDir)
	if errors.Is(err, fs.ErrNotExist) {
		return certs, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lotw: certificate directory: %w", err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.EqualFold(filepath.Ext(e.Name()), ".p12") {
			continue
		}
		c, err := LoadCert(filepath.Join(defaultDir, e.Name()))
		if err != nil {
			return nil, err
		}
		if !replaced[c.Callsign] {
			certs = append(certs, c)
		}
	}
	return certs, nil
}

// expandHome replaces a leading ~ in path with the home directory.
func expandHome(path string) (string, error) {
	if path != "~" && !strings.HasPrefix(path, "~/") {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("lotw: certificate path %s: %w", path, err)
	}
	return filepath.Join(home, strings.TrimPrefix(path, "~")), nil
}

// SkipReason says why a QSO cannot be uploaded to LoTW.
type SkipReason int

// Reasons a QSO is skipped. SelectCert checks the certificate reasons in
// this order.
const (
	// SkipNoCertificate means there is no certificate for the station
	// callsign.
	SkipNoCertificate SkipReason = iota + 1
	// SkipDXCC means no certificate for the callsign has the DXCC entity
	// of the station.
	SkipDXCC
	// SkipExpired means every remaining certificate is expired or not yet
	// valid.
	SkipExpired
	// SkipDateRange means the QSO date is outside the QSO dates of every
	// remaining certificate.
	SkipDateRange
	// SkipMode means the QSO has no call, no known band or no mode. LoTW
	// requires all three.
	SkipMode
)

// String returns a short description of the reason for a summary line.
func (r SkipReason) String() string {
	switch r {
	case SkipNoCertificate:
		return "no certificate"
	case SkipDXCC:
		return "certificate DXCC mismatch"
	case SkipExpired:
		return "certificate expired"
	case SkipDateRange:
		return "outside certificate QSO dates"
	case SkipMode:
		return "missing call, band or mode"
	default:
		return fmt.Sprintf("SkipReason(%d)", int(r))
	}
}

// SelectCert picks the certificate to sign a QSO made by stationCall at
// qsoStart. A stationDXCC of 0 means the station entity is unknown, and
// then any entity is accepted. Certificates are narrowed by callsign, DXCC
// entity, validity at now and QSO dates, in that order. The first
// certificate left wins. When none is left, ok is false and reason names
// the step that removed the last candidates.
func SelectCert(certs []Cert, stationCall string, stationDXCC int, qsoStart, now time.Time) (cert Cert, reason SkipReason, ok bool) {
	call := strings.ToUpper(strings.TrimSpace(stationCall))
	steps := []struct {
		reason SkipReason
		keep   func(Cert) bool
	}{
		{SkipNoCertificate, func(c Cert) bool { return c.Callsign == call }},
		{SkipDXCC, func(c Cert) bool { return stationDXCC == 0 || c.DXCC == stationDXCC }},
		{SkipExpired, func(c Cert) bool { return !now.Before(c.NotBefore) && !now.After(c.NotAfter) }},
		{SkipDateRange, func(c Cert) bool { return c.coversQSO(qsoStart) }},
	}
	candidates := certs
	for _, step := range steps {
		var kept []Cert
		for _, c := range candidates {
			if step.keep(c) {
				kept = append(kept, c)
			}
		}
		if len(kept) == 0 {
			return Cert{}, step.reason, false
		}
		candidates = kept
	}
	return candidates[0], 0, true
}

// coversQSO reports whether a QSO started at t falls within the QSO dates
// of the certificate.
func (c Cert) coversQSO(t time.Time) bool {
	if !c.QSONotBefore.IsZero() && t.Before(c.QSONotBefore) {
		return false
	}
	return c.QSONotAfter.IsZero() || t.Before(c.QSONotAfter.AddDate(0, 0, 1))
}
