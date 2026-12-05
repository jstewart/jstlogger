package main

import (
	"bytes"
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/config"
	"github.com/jstewart/jstlogger/internal/logbook"
	"github.com/jstewart/jstlogger/internal/lotw"
	"github.com/jstewart/jstlogger/internal/secrettest"
	"github.com/jstewart/jstlogger/internal/tui"
	"github.com/jstewart/jstlogger/internal/useragent"
)

// testLoTWFeed is a small LoTW activity feed with one malformed row.
const testLoTWFeed = "W1AW,2026-11-01,12:00:00\nK1ABC,2026-10-01,00:00:00\nbad row\n"

// lotwFeed is a fake LoTW activity feed. It serves testLoTWFeed with an
// ETag, answers 304 to a matching If-None-Match, and fails every request
// with status when that is set.
type lotwFeed struct {
	mu       sync.Mutex
	status   int
	requests int
	agents   []string
}

func (f *lotwFeed) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.requests++
	f.agents = append(f.agents, r.UserAgent())
	if f.status != 0 {
		w.WriteHeader(f.status)
		return
	}
	w.Header().Set("ETag", `"v1"`)
	if r.Header.Get("If-None-Match") == `"v1"` {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	_, _ = fmt.Fprint(w, testLoTWFeed)
}

// requestCount returns the number of requests served.
func (f *lotwFeed) requestCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.requests
}

// serveLoTWFeed starts f on an httptest server and points the LoTW sync at
// it for the duration of the test.
func serveLoTWFeed(t *testing.T, f *lotwFeed) {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	orig := lotwFeedURL
	lotwFeedURL = srv.URL
	t.Cleanup(func() { lotwFeedURL = orig })
}

func TestRunSyncLoTW(t *testing.T) {
	f := &lotwFeed{}
	serveLoTWFeed(t, f)
	p := writeConfig(t, validConfig)
	vars := map[string]string{"XDG_CONFIG_HOME": t.TempDir(), "XDG_DATA_HOME": t.TempDir()}

	r := invoke(t, vars, nil, "-c", p, "--sync-lotw")
	require.Equal(t, 0, r.code, r.stderr)
	assert.False(t, r.tuiCalled)
	assert.Equal(t, "LoTW: 2 users (1 row skipped)\n", r.stdout)

	r = invoke(t, vars, nil, "-c", p, "--sync-lotw")
	require.Equal(t, 0, r.code, r.stderr)
	assert.Equal(t, "LoTW: feed unchanged\n", r.stdout, "a second sync is conditional")
	assert.Equal(t, 2, f.requestCount(), "--sync-lotw syncs even when the feed is fresh")
	assert.Equal(t, []string{useragent.String(version), useragent.String(version)}, f.agents, "requests name jstlogger")

	// The users are stored in the logbook.
	store, err := logbook.Open(t.Context(), filepath.Join(vars["XDG_DATA_HOME"], "jstlogger", "logbook.db"), logbook.Options{})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, store.Close()) })
	_, ok, err := lotw.NewStore(store.DB()).LastUpload(t.Context(), "W1AW")
	require.NoError(t, err)
	assert.True(t, ok)
}

func TestRunSyncLoTWError(t *testing.T) {
	serveLoTWFeed(t, &lotwFeed{status: http.StatusInternalServerError})
	p := writeConfig(t, validConfig)

	r := invoke(t, nil, nil, "-c", p, "--sync-lotw")
	assert.Equal(t, 1, r.code)
	assert.Empty(t, r.stdout)
	assert.Contains(t, r.stderr, "syncing LoTW")
	assert.Contains(t, r.stderr, "500")
	assert.False(t, r.tuiCalled)
}

func TestRunHelpDescribesSyncLoTW(t *testing.T) {
	r := invoke(t, nil, nil, "--help")
	assert.Equal(t, 0, r.code)
	assert.Contains(t, r.stderr, "--sync-lotw")
}

func TestLoTWSummary(t *testing.T) {
	tests := []struct {
		res  lotw.Result
		want string
	}{
		{lotw.Result{Users: 237123, Skipped: 2}, "LoTW: 237123 users (2 rows skipped)"},
		{lotw.Result{Users: 1, Skipped: 1}, "LoTW: 1 user (1 row skipped)"},
		{lotw.Result{Users: 10}, "LoTW: 10 users"},
		{lotw.Result{NotModified: true}, "LoTW: feed unchanged"},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.want, lotwSummary(tt.res))
	}
}

// newTestLoTWSyncer returns a syncer on a fresh logbook, fetching from f.
func newTestLoTWSyncer(t *testing.T, f *lotwFeed) *lotw.Syncer {
	t.Helper()
	serveLoTWFeed(t, f)
	store, err := logbook.Open(t.Context(), filepath.Join(t.TempDir(), "logbook.db"), logbook.Options{})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, store.Close()) })
	return newLoTWSyncer(lotw.NewStore(store.DB()), newTransport())
}

// recordSends returns a send func that records the messages sent.
func recordSends() (func(tea.Msg), func() []tea.Msg) {
	var mu sync.Mutex
	var msgs []tea.Msg
	return func(msg tea.Msg) {
			mu.Lock()
			defer mu.Unlock()
			msgs = append(msgs, msg)
		}, func() []tea.Msg {
			mu.Lock()
			defer mu.Unlock()
			return append([]tea.Msg(nil), msgs...)
		}
}

func TestSyncLoTWInBackground(t *testing.T) {
	f := &lotwFeed{}
	s := newTestLoTWSyncer(t, f)
	send, sent := recordSends()

	syncLoTWInBackground(t.Context(), s, slog.New(slog.DiscardHandler), send)
	assert.Equal(t, []tea.Msg{tui.LoTWSynced{}}, sent(), "a stale feed is synced")

	syncLoTWInBackground(t.Context(), s, slog.New(slog.DiscardHandler), send)
	assert.Len(t, sent(), 1, "a fresh feed is not synced again, and nothing is sent")
	assert.Equal(t, 1, f.requestCount())
}

func TestSyncLoTWInBackgroundError(t *testing.T) {
	s := newTestLoTWSyncer(t, &lotwFeed{status: http.StatusServiceUnavailable})
	send, sent := recordSends()

	syncLoTWInBackground(t.Context(), s, slog.New(slog.DiscardHandler), send)
	msgs := sent()
	require.Len(t, msgs, 1)
	synced, ok := msgs[0].(tui.LoTWSynced)
	require.True(t, ok)
	assert.ErrorContains(t, synced.Err, "503")
}

func TestSyncLoTWInBackgroundCanceled(t *testing.T) {
	s := newTestLoTWSyncer(t, &lotwFeed{})
	send, sent := recordSends()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()

	syncLoTWInBackground(ctx, s, slog.New(slog.DiscardHandler), send)
	assert.Empty(t, sent(), "a sync stopped by exit is not reported")
}

func TestSyncLoTWCanceledErrorIsCanceled(t *testing.T) {
	// The canceled check in syncLoTWInBackground relies on the syncer
	// wrapping the context error.
	s := newTestLoTWSyncer(t, &lotwFeed{})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := s.Sync(ctx)
	assert.ErrorIs(t, err, context.Canceled)
}

// lotwConfig is validConfig with a LoTW login. The password comes from
// config.EnvLoTWPassword, so the config file holds none.
const lotwConfig = validConfig + `
[lotw]
username = "n0call"
`

// lotwQSOServer is a fake LoTW for the QSO sync. It serves report to every
// report request and records the queries.
type lotwQSOServer struct {
	report string

	mu      sync.Mutex
	queries []url.Values
	agents  []string
}

func (f *lotwQSOServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.queries = append(f.queries, r.URL.Query())
	f.agents = append(f.agents, r.UserAgent())
	_, _ = fmt.Fprint(w, f.report)
}

// serveLoTWQSOs starts f on an httptest server and points the QSO sync
// at it for the duration of the test.
func serveLoTWQSOs(t *testing.T, f *lotwQSOServer) {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	useLoTWURLs(t, srv.URL)
}

// useLoTWURLs points the QSO sync's upload and report requests at base
// for the duration of the test.
func useLoTWURLs(t *testing.T, base string) {
	t.Helper()
	origUpload, origReport := lotwUploadURL, lotwReportURL
	lotwUploadURL, lotwReportURL = base+"/upload", base+"/report"
	t.Cleanup(func() { lotwUploadURL, lotwReportURL = origUpload, origReport })
}

// lotwVars returns the environment of a LoTW sync test: fresh config and
// data directories, and the LoTW password.
func lotwVars(t *testing.T) map[string]string {
	t.Helper()
	return map[string]string{
		"XDG_CONFIG_HOME":      t.TempDir(),
		"XDG_DATA_HOME":        t.TempDir(),
		config.EnvLoTWPassword: "secret",
	}
}

// openRunLogbook opens the logbook a run with vars uses, and closes it
// when the test ends.
func openRunLogbook(t *testing.T, vars map[string]string) *logbook.SQLiteStore {
	t.Helper()
	store, err := logbook.Open(t.Context(), filepath.Join(vars["XDG_DATA_HOME"], "jstlogger", "logbook.db"), logbook.Options{})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, store.Close()) })
	return store
}

// addLoTWTestQSO adds a 20m FT8 QSO with K1ABC to the logbook a run with
// vars uses.
func addLoTWTestQSO(t *testing.T, vars map[string]string) {
	t.Helper()
	dir := filepath.Join(vars["XDG_DATA_HOME"], "jstlogger")
	require.NoError(t, os.MkdirAll(dir, 0o700))
	store, err := logbook.Open(t.Context(), filepath.Join(dir, "logbook.db"), logbook.Options{})
	require.NoError(t, err)
	_, err = store.Add(t.Context(), logbook.QSO{
		Call:            "K1ABC",
		StationCallsign: "N0CALL",
		StartUTC:        time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC),
		Band:            "20m",
		Mode:            "FT8",
	})
	require.NoError(t, err)
	require.NoError(t, store.Close())
}

// k1abcReport is a LoTW report confirming the QSO addLoTWTestQSO adds.
const k1abcReport = "ARRL Logbook of the World Status Report\nGenerated at 2026-11-28 14:00:00\n\n" +
	"<PROGRAMID:4>LoTW\n<eoh>\n\n" +
	"<STATION_CALLSIGN:6>N0CALL\n<CALL:5>K1ABC\n<BAND:3>20M\n<MODE:3>FT8\n" +
	"<QSO_DATE:8>20261101\n<TIME_ON:6>120000\n<QSLRDATE:8>20261105\n<QSL_RCVD:1>Y\n<eor>\n\n"

func TestRunSyncLoTWQSOs(t *testing.T) {
	f := &lotwQSOServer{report: k1abcReport}
	serveLoTWQSOs(t, f)
	p := writeConfig(t, lotwConfig)
	vars := lotwVars(t)
	addLoTWTestQSO(t, vars)

	r := invoke(t, vars, nil, "-c", p, "--sync-lotw-qsos")
	require.Equal(t, 0, r.code, r.stderr)
	assert.False(t, r.tuiCalled)
	assert.Equal(t, "LoTW: 0 uploaded, 1 skipped (no certificate), 1 confirmed\n", r.stdout)
	assert.NotContains(t, r.stderr, "secret")

	require.Len(t, f.queries, 1)
	assert.Equal(t, "n0call", f.queries[0].Get("login"))
	assert.Equal(t, "secret", f.queries[0].Get("password"))
	assert.Equal(t, []string{"jstlogger/" + version}, f.agents)

	store := openRunLogbook(t, vars)
	_, synced, err := lotw.NewStore(store.DB()).LastQSOSync(t.Context())
	require.NoError(t, err)
	assert.True(t, synced, "the sync time is recorded")
}

func TestRunSyncLoTWQSOsNotConfigured(t *testing.T) {
	p := writeConfig(t, validConfig)

	r := invoke(t, nil, nil, "-c", p, "--sync-lotw-qsos")
	assert.Equal(t, 1, r.code)
	assert.Empty(t, r.stdout)
	assert.Contains(t, r.stderr, "LoTW is not configured: set [lotw] in the config")
	assert.False(t, r.tuiCalled)
}

func TestRunSyncLoTWQSOsError(t *testing.T) {
	serveLoTWQSOs(t, &lotwQSOServer{report: "Username/password incorrect"})
	p := writeConfig(t, lotwConfig)
	vars := lotwVars(t)
	addLoTWTestQSO(t, vars)

	r := invoke(t, vars, nil, "-c", p, "--sync-lotw-qsos")
	assert.Equal(t, 1, r.code)
	assert.Empty(t, r.stdout)
	assert.Contains(t, r.stderr, "syncing QSOs with LoTW")
	assert.Contains(t, r.stderr, "username or password incorrect")
	assert.NotContains(t, r.stderr, "secret")
}

func TestRunSyncLoTWQSOsBadCertificate(t *testing.T) {
	serveLoTWQSOs(t, &lotwQSOServer{report: k1abcReport})
	p := writeConfig(t, lotwConfig)
	vars := lotwVars(t)
	certDir := filepath.Join(vars["XDG_CONFIG_HOME"], "jstlogger", "lotw")
	require.NoError(t, os.MkdirAll(certDir, 0o700))
	require.NoError(t, os.WriteFile(filepath.Join(certDir, "bad.p12"), []byte("not a certificate"), 0o600))

	r := invoke(t, vars, nil, "-c", p, "--sync-lotw-qsos")
	assert.Equal(t, 1, r.code)
	assert.Empty(t, r.stdout)
	assert.Contains(t, r.stderr, "load LoTW certificates")
	assert.Contains(t, r.stderr, "bad.p12")
}

func TestRunHelpDescribesSyncLoTWQSOs(t *testing.T) {
	r := invoke(t, nil, nil, "--help")
	assert.Equal(t, 0, r.code)
	assert.Contains(t, r.stderr, "--sync-lotw-qsos")
	assert.Contains(t, r.stderr, "upload pending QSOs to LoTW and download confirmations now, then exit")
}

func TestRunSyncLoTWQSOsExclusive(t *testing.T) {
	r := invoke(t, nil, nil, "--sync-lotw", "--sync-lotw-qsos")
	assert.Equal(t, exitUsage, r.code)
	assert.Contains(t, r.stderr, "mutually exclusive")
}

// newTestQSOSyncer returns the TUI LoTW syncer for cfg on a fresh logbook,
// with the certificates in a fresh directory that prepare may fill. It
// also returns the log the syncer writes to and the logbook.
func newTestQSOSyncer(t *testing.T, cfg config.Config, prepare func(certDir string)) (tui.LoTWSyncer, *bytes.Buffer, *logbook.SQLiteStore) {
	t.Helper()
	vars := lotwVars(t)
	certDir := filepath.Join(vars["XDG_CONFIG_HOME"], "jstlogger", "lotw")
	require.NoError(t, os.MkdirAll(certDir, 0o700))
	if prepare != nil {
		prepare(certDir)
	}
	store := openTestLogbook(t)
	var log bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&log, nil))
	return newLoTWQSOSyncer(cfg, env(vars), store, store, logger), &log, store
}

func TestLoTWQSOSyncerCertificateError(t *testing.T) {
	cfg := config.Config{LoTW: config.LoTW{Username: "n0call", Password: "secret"}}
	s, log, _ := newTestQSOSyncer(t, cfg, func(dir string) {
		require.NoError(t, os.WriteFile(filepath.Join(dir, "bad.p12"), []byte("not a certificate"), 0o600))
	})

	assert.Contains(t, log.String(), "level=WARN")
	assert.Contains(t, log.String(), "bad.p12")
	assert.NotContains(t, log.String(), "secret")

	_, err := s.Pending(t.Context(), nil)
	require.Error(t, err, "the sync reports the certificate error")
	assert.Contains(t, err.Error(), "bad.p12")
	_, err = s.Run(t.Context(), nil, nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "bad.p12")
}

func TestLoTWQSOSyncer(t *testing.T) {
	serveLoTWQSOs(t, &lotwQSOServer{report: k1abcReport})
	cfg := config.Config{LoTW: config.LoTW{Username: "n0call", Password: "secret"}}
	s, log, _ := newTestQSOSyncer(t, cfg, nil)
	assert.Empty(t, log.String())

	n, err := s.Pending(t.Context(), nil)
	require.NoError(t, err)
	assert.Zero(t, n)
	_, synced, err := s.LastSync(t.Context())
	require.NoError(t, err)
	assert.False(t, synced)

	res, err := s.Run(t.Context(), nil, func(lotw.Progress) {})
	require.NoError(t, err)
	assert.Equal(t, "Nothing to upload, 0 confirmed", res.Summary())
	_, synced, err = s.LastSync(t.Context())
	require.NoError(t, err)
	assert.True(t, synced, "the sync time is recorded")
}

func TestLoTWQSOSyncerWritesThroughTheGivenStore(t *testing.T) {
	serveLoTWQSOs(t, &lotwQSOServer{report: k1abcReport})
	vars := lotwVars(t)
	store := openTestLogbook(t)
	q, err := store.Add(t.Context(), logbook.QSO{
		Call: "K1ABC", StationCallsign: "N0CALL", StartUTC: time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC),
		Band: "20m", Mode: "FT8",
	})
	require.NoError(t, err)
	// Once the tracker is waited on, as runTUI does when the UI quits, the
	// sync's writes are refused rather than raced with the logbook closing.
	writes := logbook.TrackWrites(store)
	writes.Wait()
	cfg := config.Config{LoTW: config.LoTW{Username: "n0call", Password: "secret"}}
	s := newLoTWQSOSyncer(cfg, env(vars), store, writes, slog.New(slog.DiscardHandler))

	_, err = s.Run(t.Context(), nil, func(lotw.Progress) {})

	require.ErrorIs(t, err, logbook.ErrClosing)
	got, err := store.Get(t.Context(), q.ID)
	require.NoError(t, err)
	assert.Equal(t, q.Confirmations, got.Confirmations, "the confirmation is not written")
}

func TestLoTWQSOSyncerLogsUnmatched(t *testing.T) {
	serveLoTWQSOs(t, &lotwQSOServer{report: k1abcReport})
	cfg := config.Config{LoTW: config.LoTW{Username: "n0call", Password: "secret"}}
	s, log, store := newTestQSOSyncer(t, cfg, nil)
	_, err := store.Add(t.Context(), logbook.QSO{
		Call: "W9XYZ", StationCallsign: "N0CALL", StartUTC: time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC),
		Band: "20m", Mode: "FT8",
		Confirmations: []logbook.Confirmation{{Service: logbook.ServiceLoTW, Sent: "Y"}},
	})
	require.NoError(t, err)

	res, err := s.Run(t.Context(), nil, func(lotw.Progress) {})

	require.NoError(t, err)
	assert.Equal(t, 1, res.Unmatched)
	assert.Contains(t, log.String(), "lotw confirmation matched no QSO")
	assert.Contains(t, log.String(), "call=K1ABC")
	assert.NotContains(t, log.String(), "secret")
}

// assertNoLoTWPassword asserts that s holds secrettest.Password in none
// of the forms a request URL could carry it in, and no password parameter.
func assertNoLoTWPassword(t *testing.T, s string) {
	t.Helper()
	secrettest.AssertNotLeaked(t, s, secrettest.Password, "s3cr", "password=")
}

// droppingLoTWServer points the QSO sync at a LoTW that drops the
// connection of every request, so that each fails in transport, for the
// duration of the test. It returns a counter of the report requests.
func droppingLoTWServer(t *testing.T) *atomic.Int32 {
	t.Helper()
	var reports atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/report" {
			reports.Add(1)
		}
		hj, ok := w.(http.Hijacker)
		if !ok {
			http.Error(w, "cannot hijack", http.StatusInternalServerError)
			return
		}
		conn, _, err := hj.Hijack()
		if err != nil {
			return
		}
		_ = conn.Close()
	}))
	t.Cleanup(srv.Close)
	useLoTWURLs(t, srv.URL)
	return &reports
}

// newDebugQSOSyncer returns the TUI LoTW syncer for cfg on a fresh
// logbook holding one QSO, so that a sync downloads confirmations. The
// syncer logs at debug level to the returned buffer.
func newDebugQSOSyncer(t *testing.T, cfg config.Config) (tui.LoTWSyncer, *bytes.Buffer) {
	t.Helper()
	vars := lotwVars(t)
	store := openTestLogbook(t)
	_, err := store.Add(t.Context(), logbook.QSO{
		Call: "K1ABC", StationCallsign: "N0CALL", StartUTC: time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC),
		Band: "20m", Mode: "FT8",
	})
	require.NoError(t, err)
	var log bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&log, &slog.HandlerOptions{Level: slog.LevelDebug}))
	return newLoTWQSOSyncer(cfg, env(vars), store, store, logger), &log
}

func TestLoTWQSOSyncerNetworkErrorHidesPassword(t *testing.T) {
	reports := droppingLoTWServer(t)
	cfg := config.Config{LoTW: config.LoTW{Username: "n0call", Password: secrettest.Password}}
	s, log := newDebugQSOSyncer(t, cfg)

	_, err := s.Run(t.Context(), nil, func(lotw.Progress) {})

	require.Error(t, err)
	var ue *url.Error
	require.ErrorAs(t, err, &ue)
	assert.Positive(t, reports.Load(), "the download was attempted")
	assertNoLoTWPassword(t, err.Error())
	assertNoLoTWPassword(t, log.String())
}

func TestLoTWQSOSyncerWrongPasswordHidesPassword(t *testing.T) {
	serveLoTWQSOs(t, &lotwQSOServer{report: "<html>Username/password incorrect</html>"})
	cfg := config.Config{LoTW: config.LoTW{Username: "n0call", Password: secrettest.Password}}
	s, log := newDebugQSOSyncer(t, cfg)

	_, err := s.Run(t.Context(), nil, func(lotw.Progress) {})

	require.ErrorIs(t, err, lotw.ErrAuth)
	assertNoLoTWPassword(t, err.Error())
	assertNoLoTWPassword(t, log.String())
}

func TestRunSyncLoTWQSOsNetworkErrorHidesPassword(t *testing.T) {
	reports := droppingLoTWServer(t)
	p := writeConfig(t, lotwConfig)
	vars := lotwVars(t)
	vars[config.EnvLoTWPassword] = secrettest.Password
	addLoTWTestQSO(t, vars)

	r := invoke(t, vars, nil, "-c", p, "--sync-lotw-qsos")

	assert.Equal(t, 1, r.code)
	assert.Contains(t, r.stderr, "syncing QSOs with LoTW")
	assert.Positive(t, reports.Load(), "the download was attempted")
	assertNoLoTWPassword(t, r.stdout)
	assertNoLoTWPassword(t, r.stderr)
}

// unmatchedReport is k1abcReport with a second record that matches no QSO.
const unmatchedReport = k1abcReport +
	"<STATION_CALLSIGN:6>N0CALL\n<CALL:4>N0PE\n<BAND:3>20M\n<MODE:3>FT8\n" +
	"<QSO_DATE:8>20261101\n<TIME_ON:6>120000\n<QSLRDATE:8>20261105\n<QSL_RCVD:1>Y\n<eor>\n\n"

func TestRunSyncLoTWQSOsLogsUnmatched(t *testing.T) {
	serveLoTWQSOs(t, &lotwQSOServer{report: unmatchedReport})
	p := writeConfig(t, lotwConfig)
	vars := lotwVars(t)
	addLoTWTestQSO(t, vars)

	r := invoke(t, vars, nil, "-c", p, "--sync-lotw-qsos")

	require.Equal(t, 0, r.code, r.stderr)
	assert.Equal(t, "LoTW: 0 uploaded, 1 skipped (no certificate), 1 confirmed, 1 unmatched\n", r.stdout)
	assert.Contains(t, r.stderr, "level=INFO")
	assert.Contains(t, r.stderr, "lotw confirmation matched no QSO")
	assert.Contains(t, r.stderr, "call=N0PE")
	assert.NotContains(t, r.stderr, "secret")
}

func TestLoTWStations(t *testing.T) {
	stations := map[string]config.Station{
		"rover": {Name: "rover", Callsign: "W1AW/4", Gridsquare: "EM85"},
		"home": {
			Name: "home", Callsign: "W1AW", Gridsquare: "FN31pr", DXCC: 291, CQZone: 5, ITUZone: 8,
			IOTAReference: "NA-001", State: "CT", County: "Hartford",
		},
	}
	assert.Equal(t, []lotw.StationProfile{
		{Name: "home", Callsign: "W1AW", DXCC: 291, Grid: "FN31pr", CQZ: 5, ITUZ: 8, IOTA: "NA-001", State: "CT", County: "Hartford"},
		{Name: "rover", Callsign: "W1AW/4", Grid: "EM85"},
	}, lotwStations(stations))
}
