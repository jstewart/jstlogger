package lotw

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const reportBody = `ARRL Logbook of the World Status Report
Generated at 2026-11-28 14:00:00
for w1aw
Query:
    QSL ONLY: YES

<PROGRAMID:4>LoTW
<APP_LoTW_LASTQSL:19>2026-11-27 10:11:12
<eoh>

<APP_LoTW_OWNCALL:4>W1AW
<STATION_CALLSIGN:4>w1aw
<CALL:5>k1abc
<BAND:3>20M
<FREQ:8>14.07400
<MODE:3>FT8
<APP_LoTW_MODEGROUP:4>DATA
<QSO_DATE:8>20250301
<TIME_ON:6>123456
<QSL_RCVD:1>Y
<QSLRDATE:8>20251110
<GRIDSQUARE:6>FN42ab
<STATE:2>MA
<CNTY:12>MA,Middlesex
<CQZ:2>05
<ITUZ:1>8
<DXCC:3>291
<eor>

<STATION_CALLSIGN:4>W1AW
<CALL:6>VE2XYZ
<BAND:2>2M
<MODE:4>MFSK
<SUBMODE:3>FT4
<QSO_DATE:8>20250302
<TIME_ON:4>0102
<PROP_MODE:3>SAT
<SAT_NAME:4>AO-7
<QSL_RCVD:1>Y
<QSLRDATE:8>20251111
<eor>

<STATION_CALLSIGN:4>W1AW
<CALL:4>N0NE
<BAND:3>40M
<MODE:2>CW
<QSO_DATE:8>20250303
<TIME_ON:4>0000
<QSL_RCVD:1>N
<eor>

<APP_LoTW_EOF>
`

// reportServer serves body for every request and records the last query.
func reportServer(t *testing.T, status int, body string, query *url.Values) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if query != nil {
			*query = r.URL.Query()
		}
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestReportFetchParses(t *testing.T) {
	srv := reportServer(t, http.StatusOK, reportBody, nil)
	recs, err := ReportClient{URL: srv.URL, Client: srv.Client()}.Fetch(t.Context(), ReportQuery{Username: "w1aw", Password: "pw"})
	require.NoError(t, err)
	require.Len(t, recs, 2, "only confirmed records")

	assert.Equal(t, ReportRecord{
		StationCallsign: "W1AW",
		Call:            "K1ABC",
		Band:            "20M",
		Mode:            "FT8",
		Start:           utc(2025, 3, 1, 12, 34, 56),
		QSLRDate:        utc(2025, 11, 10, 0, 0, 0),
		Gridsquare:      "FN42ab",
		State:           "MA",
		Cnty:            "MA,Middlesex",
		CQZ:             5,
		ITUZ:            8,
		DXCC:            291,
	}, recs[0])
	assert.Equal(t, ReportRecord{
		StationCallsign: "W1AW",
		Call:            "VE2XYZ",
		Band:            "2M",
		Mode:            "MFSK",
		Submode:         "FT4",
		Start:           utc(2025, 3, 2, 1, 2, 0),
		QSLRDate:        utc(2025, 11, 11, 0, 0, 0),
		PropMode:        "SAT",
		SatName:         "AO-7",
	}, recs[1])
}

func TestReportFetchQuery(t *testing.T) {
	base := url.Values{
		"login":         {"W1AW"},
		"password":      {"p&ss word"},
		"qso_query":     {"1"},
		"qso_qsl":       {"yes"},
		"qso_qsldetail": {"yes"},
		"qso_mydetail":  {"yes"},
	}
	with := func(k, v string) url.Values {
		out := url.Values{}
		for key, vals := range base {
			out[key] = vals
		}
		if k != "" {
			out.Set(k, v)
		}
		return out
	}
	tests := []struct {
		name  string
		query ReportQuery
		want  url.Values
	}{
		{"qsl since", ReportQuery{QSLSince: time.Date(2025, 11, 10, 15, 0, 0, 0, time.UTC)}, with("qso_qslsince", "2025-11-10")},
		{"start date", ReportQuery{StartDate: utc(2024, 2, 3, 4, 5, 6)}, with("qso_startdate", "2024-02-03")},
		{"everything", ReportQuery{}, with("", "")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got url.Values
			srv := reportServer(t, http.StatusOK, reportBody, &got)
			q := tt.query
			q.Username, q.Password = "W1AW", "p&ss word"
			_, err := ReportClient{URL: srv.URL, Client: srv.Client()}.Fetch(t.Context(), q)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestReportFetchErrors(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantErr error
		wantMsg string
	}{
		{"bad login", http.StatusOK, "<html>Username/password incorrect</html>", ErrAuth, ""},
		{"rate limit", http.StatusOK, "<html>Page Request Limit!</html>", ErrRateLimit, ""},
		{"no header", http.StatusOK, "<html>maintenance</html>", nil, "unexpected LoTW report"},
		{"http error", http.StatusServiceUnavailable, "down", nil, "503"},
		{"bad date", http.StatusOK, "ARRL Logbook of the World Status Report\n<eoh>\n<STATION_CALLSIGN:4>W1AW<CALL:3>K1A<BAND:3>20M<MODE:2>CW<QSO_DATE:8>2025XX01<TIME_ON:4>0000<QSL_RCVD:1>Y<eor>", nil, "QSO_DATE"},
		{"bad adif", http.StatusOK, "ARRL Logbook of the World Status Report\n", nil, "EOH"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := reportServer(t, tt.status, tt.body, nil)
			_, err := ReportClient{URL: srv.URL, Client: srv.Client()}.Fetch(t.Context(), ReportQuery{Username: "W1AW", Password: "secretpw"})
			require.Error(t, err)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			}
			assert.Contains(t, err.Error(), tt.wantMsg)
			assert.NotContains(t, err.Error(), "secretpw")
		})
	}
}

func TestReportFetchNetworkErrorHidesPassword(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	addr := srv.URL
	srv.Close()
	_, err := ReportClient{URL: addr}.Fetch(t.Context(), ReportQuery{Username: "W1AW", Password: sentinelPassword})
	require.Error(t, err)
	var ue *url.Error
	require.ErrorAs(t, err, &ue)
	assertNoPassword(t, err.Error())
}

// sentinelPassword is a password with characters that URL encoding
// changes, so a test can look for each form it could leak in.
const sentinelPassword = "s3cr&t;p@ss word"

// assertNoPassword asserts that s holds sentinelPassword in none of the
// forms a request URL could carry it in, and no password parameter.
func assertNoPassword(t *testing.T, s string) {
	t.Helper()
	for _, leak := range []string{sentinelPassword, url.QueryEscape(sentinelPassword), url.PathEscape(sentinelPassword), "s3cr", "password="} {
		assert.NotContains(t, s, leak)
	}
}

func TestReportFetchTooLarge(t *testing.T) {
	srv := reportServer(t, http.StatusOK, reportBody, nil)
	_, err := ReportClient{URL: srv.URL, Client: srv.Client(), MaxBytes: 100}.Fetch(t.Context(), ReportQuery{Username: "W1AW", Password: "pw"})
	require.ErrorIs(t, err, ErrReportTooLarge)
}

// redirectServers starts a server that counts its requests, and another
// that redirects every request to it with the same path and query. It
// returns the URL of the redirecting server and the request counter.
func redirectServers(t *testing.T) (string, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		_, _ = io.WriteString(w, reportBody)
	}))
	t.Cleanup(target.Close)
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+r.URL.RequestURI(), http.StatusFound)
	}))
	t.Cleanup(redirect.Close)
	return redirect.URL, &hits
}

// redirectClients are the clients a redirect test runs with: the
// default, and a caller's client that would follow redirects.
var redirectClients = []struct {
	name   string
	client *http.Client
}{
	{"default client", nil},
	{"caller client", &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return nil }}},
}

func TestReportFetchRefusesRedirects(t *testing.T) {
	for _, tt := range redirectClients {
		t.Run(tt.name, func(t *testing.T) {
			addr, hits := redirectServers(t)

			_, err := ReportClient{URL: addr, Client: tt.client}.Fetch(t.Context(), ReportQuery{Username: "W1AW", Password: sentinelPassword})

			require.ErrorIs(t, err, ErrRedirect)
			assertNoPassword(t, err.Error())
			assert.Zero(t, hits.Load(), "the redirect is not followed")
		})
	}
}
