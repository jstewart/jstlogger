package lotw

import (
	"bytes"
	"compress/gzip"
	"crypto"
	"crypto/rand"
	"crypto/sha1"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jstewart/jstlogger/internal/logbook"
)

// MaxContactsPerFile is the most QSOs the QSO sync puts in one TQ8 file.
// It is a variable so tests can make it small.
var MaxContactsPerFile = 250

// Contact is one QSO to sign and upload.
type Contact struct {
	// Station describes our station for the QSO.
	Station StationData
	// Call is the contacted callsign.
	Call string
	// Band is the ADIF band, such as "20m".
	Band string
	// Mode is the ADIF mode.
	Mode string
	// Submode is the ADIF submode.
	Submode string
	// FreqHz is the transmit frequency in Hz, 0 if unknown.
	FreqHz int64
	// FreqRxHz is the receive frequency in Hz, 0 if unknown.
	FreqRxHz int64
	// PropMode is the ADIF propagation mode, such as "SAT".
	PropMode string
	// SatName is the satellite name for a satellite QSO.
	SatName string
	// BandRx is the receive band for a split-band QSO.
	BandRx string
	// Start is when the QSO started.
	Start time.Time
}

// Field order of the signed string, which TQSL builds from the station and
// contact fields in alphabetical order.
var (
	signedStationFields = []string{
		"AU_STATE", "CA_PROVINCE", "CA_US_PARK", "CN_PROVINCE", "CQZ", "DX_US_PARK",
		"FI_KUNTA", "GRIDSQUARE", "IOTA", "ITUZ", "JA_CITY_GUN_KU", "JA_PREFECTURE",
		"RU_OBLAST", "US_COUNTY", "US_PARK", "US_STATE",
	}
	signedContactFields = []string{
		"BAND", "BAND_RX", "CALL", "FREQ", "FREQ_RX", "MODE", "PROP_MODE",
		"QSO_DATE", "QSO_TIME", "SAT_NAME",
	}
)

// BuildTQ8 builds a gzipped TQ8 file of contacts signed with cert, the
// format TQSL uploads to LoTW. ident names the program in the file
// header, such as "jstlogger 1.2.3". Contacts with equal Station share one
// tSTATION record. Every contact needs a call, band, mode and start time.
func BuildTQ8(cert Cert, ident string, contacts []Contact) ([]byte, error) {
	text, err := buildGABBI(cert, ident, contacts)
	if err != nil {
		return nil, fmt.Errorf("lotw: build tq8: %w", err)
	}
	var buf bytes.Buffer
	zw, err := gzip.NewWriterLevel(&buf, gzip.BestCompression)
	if err != nil {
		return nil, fmt.Errorf("lotw: build tq8: %w", err)
	}
	if _, err := zw.Write(text); err != nil {
		return nil, fmt.Errorf("lotw: build tq8: %w", err)
	}
	if err := zw.Close(); err != nil {
		return nil, fmt.Errorf("lotw: build tq8: %w", err)
	}
	return buf.Bytes(), nil
}

// gabbi writes the fields and records of a GABBI file.
type gabbi struct {
	buf bytes.Buffer
}

// field writes one field followed by a newline.
func (g *gabbi) field(name, value string) {
	fmt.Fprintf(&g.buf, "<%s:%d>%s\n", name, len(value), value)
}

// endRecord ends a record and writes the blank line between records.
func (g *gabbi) endRecord() {
	g.buf.WriteString("<eor>\n\n")
}

// buildGABBI builds the uncompressed TQ8 text.
func buildGABBI(cert Cert, ident string, contacts []Contact) ([]byte, error) {
	if cert.X509 == nil || cert.Key == nil {
		return nil, errors.New("certificate has no key")
	}
	if len(contacts) == 0 {
		return nil, errors.New("no contacts")
	}
	var g gabbi
	g.field("TQSL_IDENT", ident)
	g.buf.WriteString("\n")

	g.field("Rec_Type", "tCERT")
	g.field("CERT_UID", "1")
	body := wrap64(base64.StdEncoding.EncodeToString(cert.X509.Raw))
	fmt.Fprintf(&g.buf, "<CERTIFICATE:%d>%s", len(body), body)
	g.endRecord()

	// Write one tSTATION record per distinct station, numbered in order
	// of first use.
	stationUID := map[StationData]int{}
	stationSigned := map[StationData]map[string]string{}
	for _, c := range contacts {
		if _, ok := stationUID[c.Station]; ok {
			continue
		}
		uid := len(stationUID) + 1
		stationUID[c.Station] = uid
		fields := stationFields(c.Station, cert.DXCC)
		signed := make(map[string]string, len(fields))
		g.field("Rec_Type", "tSTATION")
		g.field("STATION_UID", strconv.Itoa(uid))
		g.field("CERT_UID", "1")
		g.field("CALL", cert.Callsign)
		g.field("DXCC", strconv.Itoa(cert.DXCC))
		for _, f := range fields {
			g.field(f.name, f.value)
			signed[f.name] = f.value
		}
		g.endRecord()
		stationSigned[c.Station] = signed
	}

	for i, c := range contacts {
		fields, err := contactFields(c)
		if err != nil {
			return nil, fmt.Errorf("contact %d: %w", i+1, err)
		}
		signData := signedString(stationSigned[c.Station], fields)
		sig, err := sign(cert.Key, signData)
		if err != nil {
			return nil, fmt.Errorf("contact %d: %w", i+1, err)
		}
		g.field("Rec_Type", "tCONTACT")
		g.field("STATION_UID", strconv.Itoa(stationUID[c.Station]))
		for _, f := range fields {
			g.field(f.name, f.value)
		}
		fmt.Fprintf(&g.buf, "<SIGN_LOTW_V2.0:%d:6>%s", len(sig), sig)
		g.field("SIGNDATA", signData)
		g.endRecord()
	}
	return g.buf.Bytes(), nil
}

// contactFields returns the tCONTACT fields of c in record order, leaving
// out empty optional fields.
func contactFields(c Contact) ([]field, error) {
	call := strings.ToUpper(strings.TrimSpace(c.Call))
	band := strings.ToUpper(strings.TrimSpace(c.Band))
	mode := LoTWMode(c.Mode, c.Submode)
	switch {
	case call == "":
		return nil, errors.New("no call")
	case band == "":
		return nil, errors.New("no band")
	case mode == "":
		return nil, errors.New("no mode")
	case c.Start.IsZero():
		return nil, errors.New("no start time")
	}
	fields := []field{{"CALL", call}, {"BAND", band}, {"MODE", mode}}
	add := func(name, value string) {
		if value = strings.TrimSpace(value); value != "" {
			fields = append(fields, field{name, value})
		}
	}
	// Like TQSL, a frequency outside the band it goes with is left out, so
	// LoTW does not reject the QSO, and the whole file with it.
	if onBand(c.FreqHz, c.Band) {
		add("FREQ", mhz(c.FreqHz))
	}
	if c.BandRx == "" || onBand(c.FreqRxHz, c.BandRx) {
		add("FREQ_RX", mhz(c.FreqRxHz))
	}
	add("PROP_MODE", strings.ToUpper(c.PropMode))
	add("SAT_NAME", strings.ToUpper(c.SatName))
	add("BAND_RX", strings.ToUpper(c.BandRx))
	start := c.Start.UTC()
	fields = append(fields,
		field{"QSO_DATE", start.Format(time.DateOnly)},
		field{"QSO_TIME", start.Format("15:04:05Z")},
	)
	return fields, nil
}

// onBand reports whether the frequency hz lies on band, ignoring case.
func onBand(hz int64, band string) bool {
	got, ok := logbook.BandForFreq(hz)
	return ok && strings.EqualFold(got, strings.TrimSpace(band))
}

// mhz formats a frequency in Hz as MHz with no trailing zeros, or ""
// for 0.
func mhz(hz int64) string {
	if hz <= 0 {
		return ""
	}
	return strconv.FormatFloat(float64(hz)/1e6, 'f', -1, 64)
}

// signedString builds the string LoTW verifies a contact signature
// against: the station and contact values in a fixed order, concatenated
// and upper-cased.
func signedString(station map[string]string, contact []field) string {
	values := make(map[string]string, len(contact))
	for _, f := range contact {
		values[f.name] = f.value
	}
	var sb strings.Builder
	for _, name := range signedStationFields {
		sb.WriteString(station[name])
	}
	for _, name := range signedContactFields {
		sb.WriteString(values[name])
	}
	return strings.ToUpper(sb.String())
}

// sign returns the base64 RSA SHA-1 signature of data, wrapped at 64
// characters, with a newline after every line.
func sign(key crypto.Signer, data string) (string, error) {
	sum := sha1.Sum([]byte(data))
	sig, err := key.Sign(rand.Reader, sum[:], crypto.SHA1)
	if err != nil {
		return "", fmt.Errorf("sign: %w", err)
	}
	return wrap64(base64.StdEncoding.EncodeToString(sig)), nil
}

// wrap64 splits s into lines of 64 characters, each ending in a newline.
func wrap64(s string) string {
	var sb strings.Builder
	for len(s) > 64 {
		sb.WriteString(s[:64])
		sb.WriteByte('\n')
		s = s[64:]
	}
	sb.WriteString(s)
	sb.WriteByte('\n')
	return sb.String()
}
