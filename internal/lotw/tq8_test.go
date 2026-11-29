package lotw

import (
	"bytes"
	"compress/gzip"
	"crypto"
	"crypto/rsa"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// gunzip decompresses a TQ8 file.
func gunzip(t *testing.T, data []byte) string {
	t.Helper()
	zr, err := gzip.NewReader(bytes.NewReader(data))
	require.NoError(t, err)
	out, err := io.ReadAll(zr)
	require.NoError(t, err)
	require.NoError(t, zr.Close())
	return string(out)
}

// certField returns the expected tCERT CERTIFICATE value for c.
func certField(c Cert) string {
	b64 := base64.StdEncoding.EncodeToString(c.X509.Raw)
	var sb strings.Builder
	for len(b64) > 64 {
		sb.WriteString(b64[:64] + "\n")
		b64 = b64[64:]
	}
	sb.WriteString(b64 + "\n")
	return sb.String()
}

// sigRE finds each signature field and the SIGNDATA that follows it.
var sigRE = regexp.MustCompile(`<SIGN_LOTW_V2\.0:(\d+):6>([A-Za-z0-9+/=\n]*?)<SIGNDATA:(\d+)>([^\n]*)\n`)

// signature is one parsed signature field.
type signature struct {
	field    string // the whole <SIGN_LOTW_V2.0...> field, value included
	value    string
	signData string
}

// signatures extracts and checks the signatures in a TQ8 text.
func signatures(t *testing.T, text string, c Cert) []signature {
	t.Helper()
	pub, ok := c.Key.Public().(*rsa.PublicKey)
	require.True(t, ok)
	var sigs []signature
	for _, m := range sigRE.FindAllStringSubmatch(text, -1) {
		n, err := strconv.Atoi(m[1])
		require.NoError(t, err)
		assert.Equal(t, len(m[2]), n, "signature length counts the newlines")
		require.True(t, strings.HasSuffix(m[2], "\n"))
		lines := strings.Split(strings.TrimSuffix(m[2], "\n"), "\n")
		for i, l := range lines {
			if i < len(lines)-1 {
				assert.Len(t, l, 64)
			} else {
				assert.LessOrEqual(t, len(l), 64)
			}
		}
		raw, err := base64.StdEncoding.DecodeString(strings.ReplaceAll(m[2], "\n", ""))
		require.NoError(t, err)
		n, err = strconv.Atoi(m[3])
		require.NoError(t, err)
		assert.Equal(t, len(m[4]), n)
		sum := sha1.Sum([]byte(m[4]))
		require.NoError(t, rsa.VerifyPKCS1v15(pub, crypto.SHA1, sum[:], raw), "signature verifies against SIGNDATA")
		sigs = append(sigs, signature{field: fmt.Sprintf("<SIGN_LOTW_V2.0:%s:6>%s", m[1], m[2]), value: m[2], signData: m[4]})
	}
	return sigs
}

func TestBuildTQ8US(t *testing.T) {
	c := testCert(t, defaultSpec("W1AW"))
	station := StationData{Call: "W1AW", DXCC: 291, Grid: "fn31pr", CQZ: 5, ITUZ: 8, State: "ct", County: "CT,Hartford"}
	contacts := []Contact{{
		Station: station,
		Call:    "k1abc",
		Band:    "20m",
		Mode:    "FT8",
		FreqHz:  14074000,
		Start:   utc(2025, 3, 1, 12, 34, 56),
	}}
	data, err := BuildTQ8(c, "jstlogger 1.2.3", contacts)
	require.NoError(t, err)
	text := gunzip(t, data)

	sigs := signatures(t, text, c)
	require.Len(t, sigs, 1)
	assert.Equal(t, "5FN31PR8HARTFORDCT20MK1ABC14.074FT82025-03-0112:34:56Z", sigs[0].signData)

	cert := certField(c)
	want := "<TQSL_IDENT:15>jstlogger 1.2.3\n" +
		"\n" +
		"<Rec_Type:5>tCERT\n" +
		"<CERT_UID:1>1\n" +
		"<CERTIFICATE:" + strconv.Itoa(len(cert)) + ">" + cert + "<eor>\n" +
		"\n" +
		"<Rec_Type:8>tSTATION\n" +
		"<STATION_UID:1>1\n" +
		"<CERT_UID:1>1\n" +
		"<CALL:4>W1AW\n" +
		"<DXCC:3>291\n" +
		"<GRIDSQUARE:6>FN31PR\n" +
		"<ITUZ:1>8\n" +
		"<CQZ:1>5\n" +
		"<US_STATE:2>CT\n" +
		"<US_COUNTY:8>Hartford\n" +
		"<eor>\n" +
		"\n" +
		"<Rec_Type:8>tCONTACT\n" +
		"<STATION_UID:1>1\n" +
		"<CALL:5>K1ABC\n" +
		"<BAND:3>20M\n" +
		"<MODE:3>FT8\n" +
		"<FREQ:6>14.074\n" +
		"<QSO_DATE:10>2025-03-01\n" +
		"<QSO_TIME:9>12:34:56Z\n" +
		sigs[0].field +
		"<SIGNDATA:54>5FN31PR8HARTFORDCT20MK1ABC14.074FT82025-03-0112:34:56Z\n" +
		"<eor>\n" +
		"\n"
	assert.Equal(t, want, text)
}

func TestBuildTQ8CanadaAndSatellite(t *testing.T) {
	spec := defaultSpec("VE2XYZ")
	spec.dxcc = "1"
	c := testCert(t, spec)
	station := StationData{Call: "VE2XYZ", DXCC: 1, Grid: "FN35", CQZ: 5, ITUZ: 9, State: "QC", County: "ignored"}
	contacts := []Contact{
		{Station: station, Call: "W1AW", Band: "40m", Mode: "CW", FreqHz: 7000000, Start: utc(2025, 3, 2, 1, 2, 3)},
		{
			Station: station, Call: "K1ABC", Band: "70cm", Mode: "SSB", Submode: "USB",
			FreqHz: 435100000, FreqRxHz: 145950000, PropMode: "sat", SatName: "AO-7", BandRx: "2m",
			Start: utc(2025, 3, 2, 23, 0, 0),
		},
	}
	data, err := BuildTQ8(c, "jstlogger", contacts)
	require.NoError(t, err)
	text := gunzip(t, data)

	assert.Contains(t, text, "<CA_PROVINCE:2>PQ\n")
	assert.NotContains(t, text, "ignored")
	assert.Contains(t, text, "<DXCC:1>1\n")
	assert.Equal(t, 1, strings.Count(text, "tSTATION"))
	assert.Contains(t, text, "<FREQ:1>7\n")
	assert.Contains(t, text, "<FREQ:5>435.1\n<FREQ_RX:6>145.95\n<PROP_MODE:3>SAT\n<SAT_NAME:4>AO-7\n<BAND_RX:2>2M\n")
	assert.Contains(t, text, "<BAND:4>70CM\n<MODE:3>SSB\n")

	sigs := signatures(t, text, c)
	require.Len(t, sigs, 2)
	assert.Equal(t, "PQ5FN35940MW1AW7CW2025-03-0201:02:03Z", sigs[0].signData)
	assert.Equal(t, "PQ5FN35970CM2MK1ABC435.1145.95SSBSAT2025-03-0223:00:00ZAO-7", sigs[1].signData)
}

func TestBuildTQ8DropsFrequencyOutsideBand(t *testing.T) {
	c := testCert(t, defaultSpec("W1AW"))
	station := StationData{Call: "W1AW", DXCC: 291}
	contacts := []Contact{{
		// 7.074 MHz is on 40m, not the QSO band, and 435.1 MHz is not on the
		// receive band, so TQSL would leave both out.
		Station: station, Call: "K1ABC", Band: "20m", Mode: "FT8", FreqHz: 7074000,
		FreqRxHz: 435100000, PropMode: "SAT", SatName: "ao-7", BandRx: "2m",
		Start: utc(2025, 3, 2, 1, 2, 3),
	}}
	data, err := BuildTQ8(c, "jstlogger", contacts)
	require.NoError(t, err)
	text := gunzip(t, data)

	assert.NotContains(t, text, "<FREQ:")
	assert.NotContains(t, text, "<FREQ_RX:")
	assert.Contains(t, text, "<SAT_NAME:4>AO-7\n", "the satellite name is upper-cased, as TQSL does")
	sigs := signatures(t, text, c)
	require.Len(t, sigs, 1)
	assert.Equal(t, "20M2MK1ABCFT8SAT2025-03-0201:02:03ZAO-7", sigs[0].signData)
}

func TestBuildTQ8GroupsStations(t *testing.T) {
	c := testCert(t, defaultSpec("W1AW"))
	home := StationData{Call: "W1AW", DXCC: 291, Grid: "FN31"}
	park := StationData{Call: "W1AW", DXCC: 291, Grid: "FN42"}
	contacts := []Contact{
		{Station: home, Call: "K1A", Band: "20m", Mode: "CW", Start: utc(2025, 1, 1, 0, 0, 0)},
		{Station: park, Call: "K1B", Band: "20m", Mode: "CW", Start: utc(2025, 1, 1, 0, 1, 0)},
		{Station: home, Call: "K1C", Band: "20m", Mode: "CW", Start: utc(2025, 1, 1, 0, 2, 0)},
	}
	data, err := BuildTQ8(c, "jstlogger", contacts)
	require.NoError(t, err)
	text := gunzip(t, data)

	assert.Equal(t, 2, strings.Count(text, "<Rec_Type:8>tSTATION\n"))
	assert.Contains(t, text, "<STATION_UID:1>1\n<CERT_UID:1>1\n<CALL:4>W1AW\n<DXCC:3>291\n<GRIDSQUARE:4>FN31\n<eor>")
	assert.Contains(t, text, "<STATION_UID:1>2\n<CERT_UID:1>1\n<CALL:4>W1AW\n<DXCC:3>291\n<GRIDSQUARE:4>FN42\n<eor>")
	assert.Contains(t, text, "<STATION_UID:1>1\n<CALL:3>K1A\n")
	assert.Contains(t, text, "<STATION_UID:1>2\n<CALL:3>K1B\n")
	assert.Contains(t, text, "<STATION_UID:1>1\n<CALL:3>K1C\n")
	assert.Len(t, signatures(t, text, c), 3)
}

func TestBuildTQ8Errors(t *testing.T) {
	c := testCert(t, defaultSpec("W1AW"))
	good := Contact{Call: "K1A", Band: "20m", Mode: "CW", Start: utc(2025, 1, 1, 0, 0, 0)}
	tests := []struct {
		name   string
		cert   Cert
		mutate func(*Contact)
	}{
		{"no call", c, func(q *Contact) { q.Call = "" }},
		{"no band", c, func(q *Contact) { q.Band = "" }},
		{"no mode", c, func(q *Contact) { q.Mode = "" }},
		{"no start", c, func(q *Contact) { q.Start = time.Time{} }},
		{"no key", Cert{X509: c.X509, Callsign: "W1AW", DXCC: 291}, func(*Contact) {}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := good
			tt.mutate(&q)
			_, err := BuildTQ8(tt.cert, "jstlogger", []Contact{q})
			require.Error(t, err)
		})
	}

	_, err := BuildTQ8(c, "jstlogger", nil)
	require.Error(t, err, "an empty file is not useful")
}
