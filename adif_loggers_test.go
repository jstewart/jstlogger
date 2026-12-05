package main

import (
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/adif"
	"github.com/jstewart/jstlogger/internal/logbook"
)

// loggerFixture is a synthetic ADI file modeled on another program's
// export, with the values jstlogger must keep for some of its QSOs.
type loggerFixture struct {
	file    string
	records int
	// want maps a CALL to fields its exported record must hold, beyond what
	// the round-trip comparison already checks: values jstlogger derives,
	// app-specific fields and non-ASCII text. An empty value means the field
	// must be absent.
	want map[string]map[string]string
	// moved maps a field the file holds to the field it is exported as,
	// for downloads whose card QSL fields hold the service's own
	// confirmations.
	moved map[string]string
}

// loggerFixtures lists the files in testdata/loggers. See the README there
// for what each one exercises.
var loggerFixtures = []loggerFixture{
	{file: "lotw.adi", records: 2, want: map[string]map[string]string{
		"DL1XY": {
			"APP_LOTW_MODEGROUP":     "DATA",
			"APP_LOTW_QSO_TIMESTAMP": "2026-09-15T18:45:00Z",
			"MY_CQ_ZONE":             "04",
			"BAND":                   "20m",
			"FREQ":                   "14.074",
			"CQZ":                    "14",
			// LoTW reports its own confirmations in the card QSL fields;
			// jstlogger imports them as LoTW confirmations (see the README).
			"LOTW_QSL_RCVD": "Y",
			"LOTW_QSLRDATE": "20260920",
			"QSL_RCVD":      "",
			"QSLRDATE":      "",
		},
		"JA1ABC": {"MODE": "MFSK", "SUBMODE": "FT4", "LOTW_QSL_RCVD": "Y", "QSL_RCVD": ""},
	}, moved: map[string]string{"QSL_RCVD": "LOTW_QSL_RCVD", "QSLRDATE": "LOTW_QSLRDATE"}},
	{file: "eqsl.adi", records: 2, want: map[string]map[string]string{
		"F4ABC": {
			"TIME_ON":      "193200",
			"GRIDSQUARE":   "JN18DU",
			"QSL_SENT_VIA": "E",
			"APP_EQSL_AG":  "Y",
			"QSLMSG":       "Merci pour le QSO, 73 de Hélène",
			// An eQSL inbox lists the eQSLs the other station sent us;
			// jstlogger imports them as eQSLs received (see the README).
			"EQSL_QSL_RCVD": "Y",
			"QSL_SENT":      "",
			// No MY_GRIDSQUARE, so no distance from an unrelated grid.
			"DISTANCE": "",
		},
		"EA5XYZ": {"QSLMSG": "Gracias por el contacto. Saludos desde València", "EQSL_QSL_RCVD": "Y", "QSL_SENT": ""},
	}, moved: map[string]string{"QSL_SENT": "EQSL_QSL_RCVD", "QSLSDATE": "EQSL_QSLRDATE"}},
	{file: "qrz.adi", records: 2, want: map[string]map[string]string{
		"JA1XYZ": {
			"APP_QRZLOG_LOGID": "987654321",
			"LAT":              "N035 41.000",
			"LOTW_QSL_RCVD":    "Y",
			"LOTW_QSLRDATE":    "20260712",
			"MY_NAME":          "Test Operator",
		},
		"PY2ABC": {
			"NAME":    "José Pérez",
			"QTH":     "São Paulo",
			"COMMENT": "Nice fist — ótimo sinal",
		},
	}},
	{file: "wsjtx_log.adi", records: 2, want: map[string]map[string]string{
		"K1ABC":  {"TX_PWR": "10", "COMMENT": "FT8  Sent: -12  Rcvd: -09"},
		"VE3XYZ": {"QSO_DATE_OFF": "20261102", "TIME_OFF": "000012", "SUBMODE": "FT4"},
	}},
	{file: "n1mm.adi", records: 2, want: map[string]map[string]string{
		"W1XYZ": {
			"CONTEST_ID":          "CQ-WW-CW",
			"SRX_STRING":          "5",
			"APP_N1MM_ID":         "5f1d2c3b4a5948e7a6b5c4d3e2f10a9b",
			"APP_N1MM_ISORIGINAL": "True",
			"QSO_DATE_OFF":        "20261128",
			"BAND":                "20m",
		},
		// TIME_OFF before TIME_ON with no QSO_DATE_OFF ends the next day.
		"OH2XYZ": {"QSO_DATE_OFF": "20261129", "TIME_OFF": "000004"},
	}},
	{file: "log4om.adi", records: 2, want: map[string]map[string]string{
		"DL2ABC": {
			"NAME":                           "Jürgen Müller",
			"QTH":                            "München",
			"FREQ":                           "7.155",
			"APP_L4ONG_QSO_AWARD_REFERENCES": `[{"AC":"DOK","R":"C12","G":"DOK","SUB":[],"GRA":[]}]`,
			"EQSL_QSLSDATE":                  "20260602",
		},
		"SP5ABC": {"NAME": "Łukasz Żółć", "QTH": "Łódź"},
	}},
	{file: "macloggerdx.adi", records: 2, want: map[string]map[string]string{
		"G4ABC": {
			"TIME_ON":      "235500",
			"QSO_DATE_OFF": "20260416",
			"TIME_OFF":     "000300",
			"QSL_VIA":      "BURO",
			"SFI":          "145",
		},
		"KH6ABC": {"SUBMODE": "USB", "COMMENT": "Aloha from Maui"},
	}},
	{file: "hrd.adi", records: 1, want: map[string]map[string]string{
		"VK3ABC": {
			"TX_PWR":       "100",
			"RX_PWR":       "400.00",
			"QSL_SENT":     "R",
			"QSO_COMPLETE": "Y",
			"ANT_AZ":       "270",
		},
	}},
}

// fixturePath returns the path of a file in testdata/loggers.
func fixturePath(name string) string {
	return filepath.Join("testdata", "loggers", name)
}

// importExport imports the ADI file at path into an empty logbook, checks
// the summary, exports the logbook and returns the exported file's path.
func importExport(t *testing.T, path string, records int) string {
	t.Helper()
	cfg := logbookConfig(t)
	r := runMode(t, cfg, "--import-adif", path)
	require.Equal(t, 0, r.code, r.stderr)
	require.Equal(t, fmt.Sprintf("jstlogger: imported %d QSOs, skipped 0 duplicates\n", records), r.stderr)

	out := filepath.Join(t.TempDir(), "out.adi")
	r = runMode(t, cfg, "--export-adif", out)
	require.Equal(t, 0, r.code, r.stderr)
	return out
}

// byCall indexes records by upper-case CALL, failing on a repeated call.
func byCall(t *testing.T, records []adif.Record) map[string]adif.Record {
	t.Helper()
	out := make(map[string]adif.Record, len(records))
	for _, r := range records {
		call, _ := r.Get("CALL")
		call = strings.ToUpper(strings.TrimSpace(call))
		require.NotContains(t, out, call, "fixtures must not repeat a call")
		out[call] = r
	}
	return out
}

func TestImportOtherLoggers(t *testing.T) {
	for _, fx := range loggerFixtures {
		t.Run(fx.file, func(t *testing.T) {
			exported := byCall(t, parseADIF(t, importExport(t, fixturePath(fx.file), fx.records)).Records)
			for call, fields := range fx.want {
				rec, ok := exported[call]
				require.True(t, ok, "no exported QSO with CALL %s", call)
				for name, want := range fields {
					got, _ := rec.Get(name)
					assert.Equal(t, want, got, "%s %s", call, name)
				}
			}
		})
	}
}

// derivedFields are fields jstlogger fills in on import when a record lacks
// them, so they may appear in an export but not in the original.
var derivedFields = []string{"BAND", "DISTANCE", "QSO_DATE_OFF"}

func TestRoundTripOtherLoggers(t *testing.T) {
	for _, fx := range loggerFixtures {
		t.Run(fx.file, func(t *testing.T) {
			path := fixturePath(fx.file)
			orig := byCall(t, parseADIF(t, path).Records)
			exported := byCall(t, parseADIF(t, importExport(t, path, fx.records)).Records)
			require.Len(t, exported, len(orig))

			var diffs []string
			for call, rec := range orig {
				diffs = append(diffs, compareRecords(call, rec, exported[call], fx.moved)...)
			}
			slices.Sort(diffs)
			assert.Empty(t, diffs, "QSO data lost or changed in a round trip")
		})
	}
}

// compareRecords returns how exported differs from orig once both are in
// canonical form and orig's fields are renamed as moved says: fields lost,
// changed, or added other than derivedFields. APP_JSTLOGGER_UUID, which the
// export adds, is skipped.
func compareRecords(call string, orig, exported adif.Record, moved map[string]string) []string {
	if exported == nil {
		return []string{call + ": not exported"}
	}
	a, b := canonicalFields(orig), canonicalFields(exported)
	delete(b, "APP_JSTLOGGER_UUID")
	for from, to := range moved {
		if v, ok := a[from]; ok {
			delete(a, from)
			a[to] = v
		}
	}

	var diffs []string
	for name, v := range a {
		switch got, ok := b[name]; {
		case !ok:
			diffs = append(diffs, fmt.Sprintf("%s: %s=%q lost", call, name, v))
		case got != v:
			diffs = append(diffs, fmt.Sprintf("%s: %s changed from %q to %q", call, name, v, got))
		}
	}
	for name, v := range b {
		if _, ok := a[name]; !ok && !slices.Contains(derivedFields, name) {
			diffs = append(diffs, fmt.Sprintf("%s: %s=%q added", call, name, v))
		}
	}
	return diffs
}

// canonicalFields returns r's non-empty fields by upper-case name, with
// each value in canonical form.
func canonicalFields(r adif.Record) map[string]string {
	out := make(map[string]string, len(r))
	for _, f := range r {
		name := strings.ToUpper(f.Name)
		if v := canonicalValue(name, strings.TrimSpace(f.Value)); v != "" {
			out[name] = v
		}
	}
	return out
}

// canonicalValue undoes the changes in representation that jstlogger is
// documented to make on import (see "Known differences after a round trip"
// in the README),
// so that two values compare equal when they mean the same thing.
func canonicalValue(name, v string) string {
	switch name {
	case "CALL", "STATION_CALLSIGN", "OPERATOR", "GRIDSQUARE", "MY_GRIDSQUARE", "CONT", "MODE", "SUBMODE":
		return strings.ToUpper(v)
	case "BAND":
		return strings.ToLower(v)
	case "TIME_ON", "TIME_OFF":
		if len(v) == 4 {
			return v + "00"
		}
	case "FREQ", "FREQ_RX":
		if strings.Contains(v, ".") {
			v = strings.TrimRight(strings.TrimRight(v, "0"), ".")
		}
	case "TX_PWR", "DISTANCE":
		lower, scale := strings.ToLower(v), 1.0
		switch {
		case strings.HasSuffix(lower, "kw"):
			lower, scale = lower[:len(lower)-2], 1000
		case strings.HasSuffix(lower, "w"):
			lower = lower[:len(lower)-1]
		}
		if f, err := strconv.ParseFloat(strings.TrimSpace(lower), 64); err == nil {
			return strconv.FormatFloat(f*scale, 'f', -1, 64)
		}
	case "DXCC", "CQZ", "ITUZ":
		if n, err := strconv.Atoi(v); err == nil {
			return strconv.Itoa(n)
		}
	}
	return v
}

func TestReimportOtherLoggersExport(t *testing.T) {
	// An export, imported into a fresh logbook and exported again, comes
	// back unchanged, UUIDs included: it is a fixed point.
	for _, fx := range loggerFixtures {
		t.Run(fx.file, func(t *testing.T) {
			first := importExport(t, fixturePath(fx.file), fx.records)
			second := importExport(t, first, fx.records)
			assert.Empty(t, adif.Diff(parseADIF(t, first).Records, parseADIF(t, second).Records))
		})
	}
}

// Patterns the ADIF 3.1 specification sets for ADI data.
var (
	adifFieldName = regexp.MustCompile(`^[A-Z][A-Z0-9_]*$`)
	adifTime      = regexp.MustCompile(`^([01][0-9]|2[0-3])[0-5][0-9][0-5][0-9]$`)
	adifNumber    = regexp.MustCompile(`^-?[0-9]*\.?[0-9]+$`)
)

// QSL_RCVD and its LoTW and eQSL forms take the ADIF QSL_Rcvd enumeration.
var qslRcvdStatuses = []string{"Y", "N", "R", "I", "V"}

func TestExportConformsToADIF(t *testing.T) {
	for _, fx := range loggerFixtures {
		t.Run(fx.file, func(t *testing.T) {
			file := parseADIF(t, importExport(t, fixturePath(fx.file), fx.records))
			require.NotNil(t, file.Header)
			ver, ok := file.Header.Fields.Get("ADIF_VER")
			assert.True(t, ok && ver != "", "header must give ADIF_VER")

			for _, r := range file.Records {
				call, _ := r.Get("CALL")
				for _, f := range r {
					if err := checkADIFField(f); err != nil {
						t.Errorf("%s: %v", call, err)
					}
				}
				mode, _ := r.Get("MODE")
				if sub, ok := r.Get("SUBMODE"); ok {
					assert.Contains(t, adif.Submodes(mode), sub, "%s: SUBMODE of %s", call, mode)
				}
			}
		})
	}
}

// checkADIFField checks f's name and, for the field types jstlogger
// writes itself, its value against the ADIF specification.
func checkADIFField(f adif.Field) error {
	if !adifFieldName.MatchString(f.Name) {
		return fmt.Errorf("field name %q is not upper-case ADIF", f.Name)
	}
	v := f.Value
	switch f.Name {
	case "QSO_DATE", "QSO_DATE_OFF", "QSLSDATE", "QSLRDATE",
		"LOTW_QSLSDATE", "LOTW_QSLRDATE", "EQSL_QSLSDATE", "EQSL_QSLRDATE":
		if _, err := time.Parse("20060102", v); err != nil {
			return fmt.Errorf("%s=%q is not an ADIF date", f.Name, v)
		}
	case "TIME_ON", "TIME_OFF":
		if !adifTime.MatchString(v) {
			return fmt.Errorf("%s=%q is not an HHMMSS time", f.Name, v)
		}
	case "BAND":
		if !logbook.IsBand(v) {
			return fmt.Errorf("BAND=%q is not an ADIF band", v)
		}
	case "MODE":
		if !slices.Contains(adif.Modes(), v) {
			return fmt.Errorf("MODE=%q is not an ADIF mode", v)
		}
	case "FREQ", "FREQ_RX", "TX_PWR", "DISTANCE", "DXCC", "CQZ", "ITUZ":
		if !adifNumber.MatchString(v) {
			return fmt.Errorf("%s=%q is not an ADIF number", f.Name, v)
		}
	case "QSL_SENT", "LOTW_QSL_SENT", "EQSL_QSL_SENT":
		if !slices.Contains(adif.Codes(adif.QSLSentStatuses()), v) {
			return fmt.Errorf("%s=%q is not a QSL_Sent value", f.Name, v)
		}
	case "QSL_RCVD", "LOTW_QSL_RCVD", "EQSL_QSL_RCVD":
		if !slices.Contains(qslRcvdStatuses, v) {
			return fmt.Errorf("%s=%q is not a QSL_Rcvd value", f.Name, v)
		}
	}
	return nil
}

func TestImportHeaderlessFile(t *testing.T) {
	// A file may have no header at all if it starts with a field.
	path := writeADIFFile(t, "<CALL:4>W1AW<QSO_DATE:8>20260101<TIME_ON:4>1200<BAND:3>20m<MODE:2>CW<EOR>\n")
	out := importExport(t, path, 1)
	recs := parseADIF(t, out).Records
	require.Len(t, recs, 1)
	call, _ := recs[0].Get("CALL")
	assert.Equal(t, "W1AW", call)
}

func TestImportPreambleWithoutEOH(t *testing.T) {
	// Text before the first field makes it a header, and a header must end
	// in <EOH>; nothing is imported when it doesn't.
	path := writeADIFFile(t, "Some Logger export\n<CALL:4>W1AW<QSO_DATE:8>20260101<TIME_ON:4>1200<EOR>\n")
	r := runMode(t, logbookConfig(t), "--import-adif", path)
	assert.Equal(t, 1, r.code)
	assert.Contains(t, r.stderr, "header has no <EOH>")
}

func TestImportOddCasingAndTypeIndicators(t *testing.T) {
	// Marker tags and field names in any case, and data type indicators
	// (":S", ":D", ":N") as some loggers write them, are all accepted; the
	// type indicator is not kept.
	content := "export\n<adif_ver:5>3.1.4<eOh>\n" +
		"<Call:5:S>K2ABC<qso_DATE:8:D>20260102<Time_On:6:T>030405<band:3>80M<MODE:3>ssb" +
		"<tx_pwr:3:N>100<App_MyLogger_Id:2>42<eOr>\n"
	out := importExport(t, writeADIFFile(t, content), 1)
	recs := parseADIF(t, out).Records
	require.Len(t, recs, 1)
	for name, want := range map[string]string{
		"CALL": "K2ABC", "QSO_DATE": "20260102", "TIME_ON": "030405", "BAND": "80m",
		"MODE": "SSB", "TX_PWR": "100", "APP_MYLOGGER_ID": "42",
	} {
		got, _ := recs[0].Get(name)
		assert.Equal(t, want, got, name)
	}
}

func TestImportLengthCounting(t *testing.T) {
	// Lengths count UTF-8 bytes, but a file whose lengths count characters
	// imports the same; non-ASCII text is never cut short.
	const head = "export\n<ADIF_VER:5>3.1.4<EOH>\n"
	for _, tc := range []struct {
		name, content string
	}{
		{"bytes", head +
			"<CALL:6>DL2ABC<QSO_DATE:8>20260501<TIME_ON:4>1200<NAME:15>Jürgen Müller<QTH:8>München<EOR>\n" +
			"<CALL:6>SP5ABC<QSO_DATE:8>20260502<TIME_ON:4>1300<NAME:16>Łukasz Żółć<QTH:7>Łódź<EOR>\n"},
		{"characters", head +
			"<CALL:6>DL2ABC<QSO_DATE:8>20260501<TIME_ON:4>1200<NAME:13>Jürgen Müller<QTH:7>München<EOR>\n" +
			"<CALL:6>SP5ABC<QSO_DATE:8>20260502<TIME_ON:4>1300<NAME:11>Łukasz Żółć<QTH:4>Łódź<EOR>\n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			exported := byCall(t, parseADIF(t, importExport(t, writeADIFFile(t, tc.content), 2)).Records)
			for call, want := range map[string][2]string{
				"DL2ABC": {"Jürgen Müller", "München"},
				"SP5ABC": {"Łukasz Żółć", "Łódź"},
			} {
				name, _ := exported[call].Get("NAME")
				qth, _ := exported[call].Get("QTH")
				assert.Equal(t, want, [2]string{name, qth}, call)
			}
		})
	}
}

func TestImportLengthMismatch(t *testing.T) {
	// A length that fits neither way fails the import, naming the record
	// and field, and nothing is imported.
	path := writeADIFFile(t, "<CALL:4>W1AW<QSO_DATE:8>20260101<TIME_ON:4>1200<EOR>\n"+
		"<CALL:6>DL2ABC<QSO_DATE:8>20260501<TIME_ON:4>1200<NAME:2>Jürgen<EOR>\n")
	cfg := logbookConfig(t)
	r := runMode(t, cfg, "--import-adif", path)
	assert.Equal(t, 1, r.code)
	assert.Contains(t, r.stderr, "record 2, field NAME")

	out := filepath.Join(t.TempDir(), "out.adi")
	require.Equal(t, 0, runMode(t, cfg, "--export-adif", out).code)
	assert.Empty(t, parseADIF(t, out).Records)
}

func TestImportDistanceFromOwnGrids(t *testing.T) {
	// An imported record gets a DISTANCE only from its own GRIDSQUARE and
	// MY_GRIDSQUARE, never from the configured station's grid.
	path := writeADIFFile(t, "<CALL:4>W1AW<QSO_DATE:8>20260101<TIME_ON:4>1200<GRIDSQUARE:4>JO01<MY_GRIDSQUARE:4>FN31<EOR>\n"+
		"<CALL:5>G4ABC<QSO_DATE:8>20260101<TIME_ON:4>1300<GRIDSQUARE:4>JO01<EOR>\n")
	exported := byCall(t, parseADIF(t, importExport(t, path, 2)).Records)

	dist, ok := exported["W1AW"].Get("DISTANCE")
	assert.True(t, ok && dist != "", "own grids give a distance")
	_, ok = exported["G4ABC"].Get("DISTANCE")
	assert.False(t, ok, "no MY_GRIDSQUARE gives no distance")
}
