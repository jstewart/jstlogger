package lotw

import (
	"bytes"
	"compress/gzip"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/logbook"
)

// syncNow is the current time in QSO sync tests.
var syncNow = utc(2026, 11, 28, 15, 0, 0)

// fakeLoTW serves the LoTW upload page at /upload and the report at
// /report, recording what it receives.
type fakeLoTW struct {
	t   *testing.T
	srv *httptest.Server

	mu sync.Mutex
	// uploads holds the uncompressed text of each uploaded TQ8 file.
	uploads []string
	// rejectUpload is the 1-based number of the upload to reject; 0
	// accepts every upload.
	rejectUpload int
	// report is the report body; "" serves an empty report.
	report string
	// queries holds the query of each report request.
	queries []url.Values
	// onUpload, when set, runs as each upload arrives.
	onUpload func()
	// onReport, when set, runs as each report request arrives.
	onReport func()
}

// newFakeLoTW starts a fake LoTW server that stops when the test ends.
func newFakeLoTW(t *testing.T) *fakeLoTW {
	t.Helper()
	f := &fakeLoTW{t: t}
	f.srv = httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(f.srv.Close)
	return f
}

// serve handles one request.
func (f *fakeLoTW) serve(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch r.URL.Path {
	case "/upload":
		file, _, err := r.FormFile("upfile")
		if !assert.NoError(f.t, err) {
			return
		}
		defer func() { assert.NoError(f.t, file.Close()) }()
		zr, err := gzip.NewReader(file)
		if !assert.NoError(f.t, err) {
			return
		}
		text, err := io.ReadAll(zr)
		assert.NoError(f.t, err)
		f.uploads = append(f.uploads, string(text))
		if f.onUpload != nil {
			f.onUpload()
		}
		if len(f.uploads) == f.rejectUpload {
			_, _ = io.WriteString(w, rejectedBody)
			return
		}
		_, _ = io.WriteString(w, acceptedBody)
	case "/report":
		f.queries = append(f.queries, r.URL.Query())
		if f.onReport != nil {
			f.onReport()
		}
		body := f.report
		if body == "" {
			body = lotwReport()
		}
		_, _ = io.WriteString(w, body)
	default:
		http.NotFound(w, r)
	}
}

// uploaded returns the calls in each uploaded file.
func (f *fakeLoTW) uploaded() [][]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out [][]string
	for _, text := range f.uploads {
		out = append(out, contactCalls(text))
	}
	return out
}

// reportQueries returns the queries of the report requests.
func (f *fakeLoTW) reportQueries() []url.Values {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]url.Values(nil), f.queries...)
}

// qsoSync returns a QSOSync that talks to the fake server.
func (f *fakeLoTW) qsoSync(store logbook.Store, certs ...Cert) QSOSync {
	return QSOSync{
		Store:    store,
		Certs:    certs,
		Username: "w1aw",
		Password: "secret",
		Uploader: Uploader{URL: f.srv.URL + "/upload", Client: f.srv.Client()},
		Reports:  ReportClient{URL: f.srv.URL + "/report", Client: f.srv.Client()},
		Ident:    "jstlogger test",
		Now:      func() time.Time { return syncNow },
	}
}

var contactCallRE = regexp.MustCompile(`\n<CALL:\d+>([^\n]*)\n`)

// contactCalls returns the contacted calls in a TQ8 text, in order.
func contactCalls(text string) []string {
	var calls []string
	for rec := range strings.SplitSeq(text, "<eor>") {
		if !strings.Contains(rec, "<Rec_Type:8>tCONTACT") {
			continue
		}
		if m := contactCallRE.FindStringSubmatch(rec); m != nil {
			calls = append(calls, m[1])
		}
	}
	return calls
}

// lotwReport builds a LoTW report body holding records.
func lotwReport(records ...string) string {
	return "ARRL Logbook of the World Status Report\nGenerated at 2026-11-28 14:00:00\n\n" +
		"<PROGRAMID:4>LoTW\n<eoh>\n\n" + strings.Join(records, "")
}

// reportRec builds one confirmed report record from name and value pairs.
func reportRec(pairs ...string) string {
	var sb strings.Builder
	for i := 0; i+1 < len(pairs); i += 2 {
		fmt.Fprintf(&sb, "<%s:%d>%s\n", pairs[i], len(pairs[i+1]), pairs[i+1])
	}
	sb.WriteString("<QSL_RCVD:1>Y\n<eor>\n\n")
	return sb.String()
}

// newSyncLogbook opens a migrated logbook under t.TempDir() and closes it
// when the test ends.
func newSyncLogbook(t *testing.T) *logbook.SQLiteStore {
	t.Helper()
	lb, err := logbook.Open(t.Context(), filepath.Join(t.TempDir(), "log.db"), logbook.Options{})
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, lb.Close()) })
	return lb
}

// syncQSO returns an FT8 QSO on 20m from W1AW with call at start.
func syncQSO(call string, start time.Time) logbook.QSO {
	return logbook.QSO{
		Call:            call,
		StationCallsign: "W1AW",
		StartUTC:        start,
		Band:            "20m",
		Mode:            "FT8",
	}
}

// withLoTW returns q with a LoTW confirmation of sent and rcvd.
func withLoTW(q logbook.QSO, sent, rcvd string) logbook.QSO {
	q.Confirmations = append(q.Confirmations, logbook.Confirmation{Service: logbook.ServiceLoTW, Sent: sent, Rcvd: rcvd})
	return q
}

// addQSOs stores qsos and returns their IDs.
func addQSOs(t *testing.T, lb logbook.Store, qsos ...logbook.QSO) []int64 {
	t.Helper()
	ids := make([]int64, len(qsos))
	for i, q := range qsos {
		stored, err := lb.Add(t.Context(), q)
		require.NoError(t, err)
		ids[i] = stored.ID
	}
	return ids
}

// lotwOf returns the stored LoTW confirmation of the QSO with id.
func lotwOf(t *testing.T, lb logbook.Store, id int64) logbook.Confirmation {
	t.Helper()
	q, err := lb.Get(t.Context(), id)
	require.NoError(t, err)
	for _, c := range q.Confirmations {
		if c.Service == logbook.ServiceLoTW {
			return c
		}
	}
	return logbook.Confirmation{}
}

// date returns a valid null time at midnight UTC.
func date(year int, month time.Month, day int) sql.Null[time.Time] {
	return sql.Null[time.Time]{V: utc(year, month, day, 0, 0, 0), Valid: true}
}

// fakeSyncLog records the times passed to RecordQSOSync.
type fakeSyncLog struct {
	times []time.Time
}

func (f *fakeSyncLog) RecordQSOSync(_ context.Context, t time.Time) error {
	f.times = append(f.times, t)
	return nil
}

func TestQSOSyncUploadsPendingQSOs(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	start := utc(2025, 3, 1, 12, 0, 0)
	notSent := withLoTW(syncQSO("K1N", start.Add(5*time.Minute)), "N", "N")
	notSent.Confirmations[0].RcvdDate = date(2025, 4, 1)
	ids := addQSOs(t, lb,
		syncQSO("K1NONE", start),
		withLoTW(syncQSO("K1EMPTY", start.Add(time.Minute)), "", ""),
		notSent,
		withLoTW(syncQSO("K1R", start.Add(2*time.Minute)), "R", ""),
		withLoTW(syncQSO("K1Q", start.Add(3*time.Minute)), "Q", ""),
		withLoTW(syncQSO("K1Y", start.Add(4*time.Minute)), "Y", ""),
		withLoTW(syncQSO("K1I", start.Add(6*time.Minute)), "I", ""),
	)
	s := f.qsoSync(lb, testCert(t, defaultSpec("W1AW")))
	s.Username, s.Password = "", ""

	res, err := s.Run(t.Context(), nil)

	require.NoError(t, err)
	assert.Equal(t, [][]string{{"K1NONE", "K1EMPTY", "K1R", "K1Q", "K1N"}}, f.uploaded())
	assert.Equal(t, 5, res.Uploaded)
	assert.Empty(t, res.Skipped)
	assert.True(t, res.DownloadSkipped)
	assert.Empty(t, f.reportQueries(), "no report without a login")
	assert.ElementsMatch(t, ids, res.Processed)

	for _, id := range []int64{ids[0], ids[1], ids[2], ids[3], ids[4]} {
		c := lotwOf(t, lb, id)
		assert.Equal(t, "Y", c.Sent, "QSO %d", id)
		assert.Equal(t, date(2026, 11, 28), c.SentDate, "QSO %d", id)
	}
	kept := lotwOf(t, lb, ids[2])
	assert.Equal(t, "N", kept.Rcvd, "received status kept")
	assert.Equal(t, date(2025, 4, 1), kept.RcvdDate, "received date kept")
	assert.Equal(t, "I", lotwOf(t, lb, ids[6]).Sent, "ignored QSO untouched")
	assert.False(t, lotwOf(t, lb, ids[5]).SentDate.Valid, "sent QSO untouched")
}

func TestQSOSyncSkipReasons(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	start := utc(2025, 3, 1, 12, 0, 0)

	noCert := syncQSO("K1NOCERT", start)
	noCert.StationCallsign = "K9XYZ"
	wrongDXCC := syncQSO("K1DXCC", start)
	wrongDXCC.Fields = map[string]string{"MY_DXCC": "1"}
	expired := syncQSO("K1EXP", start)
	expired.StationCallsign = "N1EXP"
	tooOld := syncQSO("K1OLD", utc(2019, 6, 1, 0, 0, 0))
	noBand := syncQSO("K1BAND", start)
	noBand.Band = ""
	noMode := syncQSO("K1MODE", start)
	noMode.Mode = ""
	noCall := syncQSO("", start)
	badBand := syncQSO("K1BADBAND", start)
	badBand.Band = "21m"
	ok := syncQSO("K1OK", start)
	ids := addQSOs(t, lb, noCert, wrongDXCC, expired, tooOld, noBand, noMode, noCall, badBand, ok)

	expiredSpec := defaultSpec("N1EXP")
	expiredSpec.notBefore, expiredSpec.notAfter = utc(2023, 1, 1, 0, 0, 0), utc(2025, 1, 1, 0, 0, 0)
	s := f.qsoSync(lb, testCert(t, defaultSpec("W1AW")), testCert(t, expiredSpec))

	res, err := s.Run(t.Context(), nil)

	require.NoError(t, err)
	assert.Equal(t, 1, res.Uploaded)
	assert.Equal(t, map[SkipReason]int{
		SkipNoCertificate: 1, SkipDXCC: 1, SkipExpired: 1, SkipDateRange: 1, SkipMode: 4,
	}, res.Skipped)
	assert.Equal(t, []int64{ids[8]}, res.Processed, "skipped QSOs stay unprocessed")
	assert.Equal(t, [][]string{{"K1OK"}}, f.uploaded())
	for _, id := range ids[:8] {
		assert.Empty(t, lotwOf(t, lb, id).Sent, "skipped QSO %d not marked sent", id)
	}
}

func TestQSOSyncNoCertificates(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	addQSOs(t, lb, syncQSO("K1A", utc(2025, 3, 1, 12, 0, 0)), syncQSO("K1B", utc(2025, 3, 1, 13, 0, 0)))

	res, err := f.qsoSync(lb).Run(t.Context(), nil)

	require.NoError(t, err)
	assert.Equal(t, map[SkipReason]int{SkipNoCertificate: 2}, res.Skipped)
	assert.Empty(t, f.uploaded())
	assert.Empty(t, res.Processed)
}

// smallBatches makes MaxContactsPerFile n until the test ends.
func smallBatches(t *testing.T, n int) {
	t.Helper()
	old := MaxContactsPerFile
	MaxContactsPerFile = n
	t.Cleanup(func() { MaxContactsPerFile = old })
}

func TestQSOSyncBatchesAndProgress(t *testing.T) {
	smallBatches(t, 2)
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	start := utc(2025, 3, 1, 12, 0, 0)
	// Added out of order: the upload follows the QSO start times.
	addQSOs(t, lb,
		syncQSO("K1C", start.Add(2*time.Hour)),
		syncQSO("K1A", start),
		syncQSO("K1E", start.Add(4*time.Hour)),
		syncQSO("K1B", start.Add(time.Hour)),
		syncQSO("K1D", start.Add(3*time.Hour)),
	)
	s := f.qsoSync(lb, testCert(t, defaultSpec("W1AW")))
	var progress []Progress
	s.Progress = func(p Progress) { progress = append(progress, p) }

	res, err := s.Run(t.Context(), nil)

	require.NoError(t, err)
	assert.Equal(t, 5, res.Uploaded)
	assert.Equal(t, [][]string{{"K1A", "K1B"}, {"K1C", "K1D"}, {"K1E"}}, f.uploaded())
	assert.Equal(t, []Progress{
		{PhaseUpload, 0, 5},
		{PhaseUpload, 2, 5},
		{PhaseUpload, 4, 5},
		{PhaseUpload, 5, 5},
		{PhaseDownload, 0, 0},
	}, progress)
}

func TestQSOSyncSplitsFilesByCertificate(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	start := utc(2025, 3, 1, 12, 0, 0)
	other := syncQSO("K1B", start.Add(time.Hour))
	other.StationCallsign = "W1AW/4"
	addQSOs(t, lb, syncQSO("K1A", start), other, syncQSO("K1C", start.Add(2*time.Hour)))

	res, err := f.qsoSync(lb, testCert(t, defaultSpec("W1AW")), testCert(t, defaultSpec("W1AW/4"))).Run(t.Context(), nil)

	require.NoError(t, err)
	assert.Equal(t, 3, res.Uploaded)
	assert.Equal(t, [][]string{{"K1A", "K1C"}, {"K1B"}}, f.uploaded())
}

func TestQSOSyncRejectedBatchAborts(t *testing.T) {
	smallBatches(t, 2)
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	f.rejectUpload = 2
	start := utc(2025, 3, 1, 12, 0, 0)
	ids := addQSOs(t, lb,
		syncQSO("K1A", start), syncQSO("K1B", start.Add(time.Hour)),
		syncQSO("K1C", start.Add(2*time.Hour)), syncQSO("K1D", start.Add(3*time.Hour)),
		syncQSO("K1E", start.Add(4*time.Hour)),
	)
	s := f.qsoSync(lb, testCert(t, defaultSpec("W1AW")))
	log := &fakeSyncLog{}
	s.SyncLog = log

	res, err := s.Run(t.Context(), nil)

	require.ErrorIs(t, err, ErrUploadRejected)
	assert.Equal(t, "lotw: upload: rejected: Signature verification failed", err.Error(),
		"the status line shows the error, so no part of it repeats")
	assert.Equal(t, 2, res.Uploaded)
	assert.Len(t, f.uploaded(), 2, "no upload after the rejected one")
	assert.Empty(t, f.reportQueries())
	assert.Empty(t, res.Processed)
	assert.Empty(t, log.times, "a failed sync is not recorded")
	assert.Equal(t, "Y", lotwOf(t, lb, ids[0]).Sent)
	assert.Equal(t, "Y", lotwOf(t, lb, ids[1]).Sent)
	for _, id := range ids[2:] {
		assert.Empty(t, lotwOf(t, lb, id).Sent, "QSO %d", id)
	}
}

func TestQSOSyncGlobalDownload(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	start := utc(2025, 3, 1, 12, 0, 0)

	// Sent but not yet confirmed; the report fills in its empty fields.
	open := withLoTW(syncQSO("K1ABC", start), "Y", "N")
	open.Confirmations[0].SentDate = date(2025, 3, 2)
	open.State = "CT"
	// Already confirmed on 2026-11-05, the latest received date.
	done := withLoTW(syncQSO("K2DEF", start.Add(time.Hour)), "Y", "Y")
	done.Confirmations[0].RcvdDate = date(2026, 11, 5)
	done.Gridsquare = "EM10"
	older := withLoTW(syncQSO("K3GHI", start.Add(2*time.Hour)), "Y", "Y")
	older.Confirmations[0].RcvdDate = date(2026, 10, 1)
	ids := addQSOs(t, lb, open, done, older)

	f.report = lotwReport(
		reportRec("STATION_CALLSIGN", "W1AW", "CALL", "K1ABC", "BAND", "20M", "MODE", "FT8",
			"QSO_DATE", "20250301", "TIME_ON", "120500", "QSLRDATE", "20261120",
			"GRIDSQUARE", "fn31pr", "STATE", "MA", "CNTY", "CT,Hartford", "CQZ", "5", "ITUZ", "8", "DXCC", "291"),
		reportRec("STATION_CALLSIGN", "W1AW", "CALL", "K2DEF", "BAND", "20M", "MODE", "FT8",
			"QSO_DATE", "20250301", "TIME_ON", "1300", "QSLRDATE", "20261105", "GRIDSQUARE", "FN20"),
		reportRec("STATION_CALLSIGN", "W1AW", "CALL", "N0PE", "BAND", "20M", "MODE", "FT8",
			"QSO_DATE", "20250301", "TIME_ON", "1200", "QSLRDATE", "20261120"),
	)
	s := f.qsoSync(lb, testCert(t, defaultSpec("W1AW")))
	log := &fakeSyncLog{}
	s.SyncLog = log

	res, err := s.Run(t.Context(), nil)

	require.NoError(t, err)
	queries := f.reportQueries()
	require.Len(t, queries, 1)
	assert.Equal(t, "2026-11-05", queries[0].Get("qso_qslsince"))
	assert.False(t, queries[0].Has("qso_startdate"))
	assert.Equal(t, "w1aw", queries[0].Get("login"))
	assert.Equal(t, 1, res.Confirmed)
	assert.Equal(t, 1, res.Unmatched)
	assert.False(t, res.DownloadSkipped)
	assert.ElementsMatch(t, ids, res.Processed)
	assert.Equal(t, []time.Time{syncNow}, log.times)

	got, err := lb.Get(t.Context(), ids[0])
	require.NoError(t, err)
	c := lotwOf(t, lb, ids[0])
	assert.Equal(t, "Y", c.Rcvd)
	assert.Equal(t, date(2026, 11, 20), c.RcvdDate)
	assert.Equal(t, "Y", c.Sent)
	assert.Equal(t, date(2025, 3, 2), c.SentDate, "sent date kept")
	assert.Equal(t, "FN31PR", got.Gridsquare)
	assert.Equal(t, "CT", got.State, "existing state kept")
	assert.Equal(t, "CT,Hartford", got.Cnty)
	assert.Equal(t, sql.Null[int]{V: 5, Valid: true}, got.CQZ)
	assert.Equal(t, sql.Null[int]{V: 8, Valid: true}, got.ITUZ)
	assert.Equal(t, sql.Null[int]{V: 291, Valid: true}, got.DXCC)

	unchanged, err := lb.Get(t.Context(), ids[1])
	require.NoError(t, err)
	assert.Equal(t, "EM10", unchanged.Gridsquare, "existing grid kept")
}

func TestQSOSyncGlobalDownloadWithoutReceivedDates(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	addQSOs(t, lb, withLoTW(syncQSO("K1ABC", utc(2025, 3, 1, 12, 0, 0)), "Y", ""))

	_, err := f.qsoSync(lb).Run(t.Context(), nil)

	require.NoError(t, err)
	queries := f.reportQueries()
	require.Len(t, queries, 1)
	assert.False(t, queries[0].Has("qso_qslsince"))
	assert.False(t, queries[0].Has("qso_startdate"))
}

func TestQSOSyncMarkedDownload(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	unmarked := withLoTW(syncQSO("K1AAA", utc(2025, 1, 1, 12, 0, 0)), "Y", "")
	markedLate := withLoTW(syncQSO("K2BBB", utc(2025, 3, 1, 12, 0, 0)), "Y", "")
	markedEarly := withLoTW(syncQSO("K3CCC", utc(2025, 2, 1, 23, 30, 0)), "Y", "")
	ids := addQSOs(t, lb, unmarked, markedLate, markedEarly)

	f.report = lotwReport(
		reportRec("STATION_CALLSIGN", "W1AW", "CALL", "K1AAA", "BAND", "20M", "MODE", "FT8",
			"QSO_DATE", "20250101", "TIME_ON", "1200", "QSLRDATE", "20261120"),
		reportRec("STATION_CALLSIGN", "W1AW", "CALL", "K2BBB", "BAND", "20M", "MODE", "FT8",
			"QSO_DATE", "20250301", "TIME_ON", "1201", "QSLRDATE", "20261121"),
	)

	res, err := f.qsoSync(lb).Run(t.Context(), []int64{ids[1], ids[2]})

	require.NoError(t, err)
	queries := f.reportQueries()
	require.Len(t, queries, 1)
	assert.Equal(t, "2025-02-01", queries[0].Get("qso_startdate"))
	assert.False(t, queries[0].Has("qso_qslsince"))
	assert.Equal(t, 1, res.Confirmed)
	assert.Zero(t, res.Unmatched, "records for unmarked QSOs are ignored")
	assert.ElementsMatch(t, []int64{ids[1], ids[2]}, res.Processed)
	assert.Equal(t, "Y", lotwOf(t, lb, ids[1]).Rcvd)
	assert.Empty(t, lotwOf(t, lb, ids[0]).Rcvd, "unmarked QSO untouched")
}

func TestQSOSyncEmptyMarkedSet(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	addQSOs(t, lb, syncQSO("K1A", utc(2025, 3, 1, 12, 0, 0)))

	res, err := f.qsoSync(lb, testCert(t, defaultSpec("W1AW"))).Run(t.Context(), []int64{})

	require.NoError(t, err)
	assert.Zero(t, res.Uploaded)
	assert.Empty(t, res.Processed)
	assert.Empty(t, f.uploaded())
	assert.Empty(t, f.reportQueries())
}

func TestQSOSyncMatchedTwiceUpdatesOnce(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	ids := addQSOs(t, lb, withLoTW(syncQSO("K1ABC", utc(2025, 3, 1, 12, 0, 0)), "Y", ""))
	f.report = lotwReport(
		reportRec("STATION_CALLSIGN", "W1AW", "CALL", "K1ABC", "BAND", "20M", "MODE", "FT8",
			"QSO_DATE", "20250301", "TIME_ON", "1200", "QSLRDATE", "20261120", "STATE", "MA"),
		reportRec("STATION_CALLSIGN", "W1AW", "CALL", "K1ABC", "BAND", "20M", "MODE", "FT8",
			"QSO_DATE", "20250301", "TIME_ON", "1201", "QSLRDATE", "20261120", "STATE", "NH", "CQZ", "5"),
	)

	res, err := f.qsoSync(lb).Run(t.Context(), nil)

	require.NoError(t, err)
	assert.Equal(t, 1, res.Confirmed)
	assert.Zero(t, res.Unmatched)
	got, err := lb.Get(t.Context(), ids[0])
	require.NoError(t, err)
	assert.Equal(t, "MA", got.State, "the second record sees the first one's fill-in")
	assert.Equal(t, sql.Null[int]{V: 5, Valid: true}, got.CQZ)
}

func TestQSOSyncAuthErrorAborts(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	f.report = "<html>Username/password incorrect</html>"
	addQSOs(t, lb, syncQSO("K1A", utc(2025, 3, 1, 12, 0, 0)))
	s := f.qsoSync(lb, testCert(t, defaultSpec("W1AW")))
	log := &fakeSyncLog{}
	s.SyncLog = log

	res, err := s.Run(t.Context(), nil)

	require.ErrorIs(t, err, ErrAuth)
	assert.NotContains(t, err.Error(), "secret")
	assert.Equal(t, 1, res.Uploaded, "partial result")
	assert.Empty(t, res.Processed)
	assert.Empty(t, log.times)
}

func TestQSOSyncCancel(t *testing.T) {
	smallBatches(t, 1)
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	addQSOs(t, lb, syncQSO("K1A", utc(2025, 3, 1, 12, 0, 0)), syncQSO("K1B", utc(2025, 3, 1, 13, 0, 0)))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := f.qsoSync(lb, testCert(t, defaultSpec("W1AW")))
	s.Progress = func(p Progress) {
		if p.Done == 1 {
			cancel()
		}
	}
	log := &fakeSyncLog{}
	s.SyncLog = log

	res, err := s.Run(ctx, nil)

	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, 1, res.Uploaded)
	assert.Equal(t, [][]string{{"K1A"}}, f.uploaded())
	assert.Empty(t, f.reportQueries())
	assert.Empty(t, log.times)
}

func TestQSOSyncStationDataFallback(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	start := utc(2025, 3, 1, 12, 0, 0)
	named := syncQSO("K1NAMED", start)
	named.MyGridsquare = "fn42"
	named.Fields = map[string]string{logbook.StationField: "portable", "MY_CQ_ZONE": "4"}
	byCall := syncQSO("K1CALL", start.Add(time.Hour))
	byCall.StationCallsign = "w1aw"
	addQSOs(t, lb, named, byCall)

	s := f.qsoSync(lb, testCert(t, defaultSpec("W1AW")))
	s.Username, s.Password = "", ""
	s.Stations = []StationProfile{
		{Name: "home", Callsign: "W1AW", DXCC: 291, Grid: "CN94", CQZ: 3, ITUZ: 6, State: "OR", County: "OR,Deschutes"},
		{Name: "portable", Callsign: "W1AW", DXCC: 291, Grid: "DM79", CQZ: 4, ITUZ: 7, IOTA: "na-001", State: "CO", County: "Denver"},
	}

	res, err := s.Run(t.Context(), nil)

	require.NoError(t, err)
	assert.Equal(t, 2, res.Uploaded)
	f.mu.Lock()
	require.Len(t, f.uploads, 1)
	text := f.uploads[0]
	f.mu.Unlock()

	assert.Contains(t, text, "<GRIDSQUARE:4>FN42\n<ITUZ:1>7\n<CQZ:1>4\n<IOTA:6>NA-001\n<US_STATE:2>CO\n<US_COUNTY:6>Denver\n",
		"QSO grid, then the named profile")
	assert.Contains(t, text, "<GRIDSQUARE:4>CN94\n<ITUZ:1>6\n<CQZ:1>3\n<US_STATE:2>OR\n<US_COUNTY:9>Deschutes\n",
		"profile found by callsign")
	assert.Contains(t, text, "<SIGNDATA:", "contacts are signed")
	assert.Contains(t, text, "3CN946DESCHUTESOR", "signed string includes the county")
}

func TestQSOSyncStationDXCCFromProfile(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	addQSOs(t, lb, syncQSO("K1A", utc(2025, 3, 1, 12, 0, 0)))
	s := f.qsoSync(lb, testCert(t, defaultSpec("W1AW")))
	s.Stations = []StationProfile{{Name: "ve", Callsign: "W1AW", DXCC: 1}}

	res, err := s.Run(t.Context(), nil)

	require.NoError(t, err)
	assert.Equal(t, map[SkipReason]int{SkipDXCC: 1}, res.Skipped)
}

func TestQSOSyncPending(t *testing.T) {
	lb := newSyncLogbook(t)
	start := utc(2025, 3, 1, 12, 0, 0)
	ids := addQSOs(t, lb,
		syncQSO("K1A", start),
		withLoTW(syncQSO("K1B", start), "Q", ""),
		withLoTW(syncQSO("K1C", start), "Y", ""),
		withLoTW(syncQSO("K1D", start), "I", ""),
	)
	s := QSOSync{Store: lb}

	tests := []struct {
		name string
		ids  []int64
		want int
	}{
		{"whole logbook", nil, 2},
		{"marked", []int64{ids[1], ids[2]}, 1},
		{"none marked", []int64{}, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.Pending(t.Context(), tt.ids)

			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestQSOSyncResultSummary(t *testing.T) {
	tests := []struct {
		name string
		res  QSOSyncResult
		want string
	}{
		{"nothing", QSOSyncResult{}, "Nothing to upload, 0 confirmed"},
		{
			"everything",
			QSOSyncResult{Uploaded: 312, Skipped: map[SkipReason]int{SkipNoCertificate: 9}, Confirmed: 41, Unmatched: 2},
			"312 uploaded, 9 skipped (no certificate), 41 confirmed, 2 unmatched",
		},
		{
			"several skip reasons in a stable order",
			QSOSyncResult{Skipped: map[SkipReason]int{SkipMode: 1, SkipNoCertificate: 2, SkipExpired: 3}},
			"0 uploaded, 6 skipped (2 no certificate, 3 certificate expired, 1 missing call, band or mode), 0 confirmed",
		},
		{"only confirmations", QSOSyncResult{Confirmed: 3}, "Nothing to upload, 3 confirmed"},
		{"zero skip counts ignored", QSOSyncResult{Uploaded: 1, Skipped: map[SkipReason]int{SkipDXCC: 0}}, "1 uploaded, 0 confirmed"},
		{
			"download skipped",
			QSOSyncResult{Uploaded: 5, DownloadSkipped: true},
			"5 uploaded; confirmations not downloaded (no LoTW login)",
		},
		{
			"download skipped with nothing to upload",
			QSOSyncResult{DownloadSkipped: true},
			"Nothing to upload; confirmations not downloaded (no LoTW login)",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.res.Summary())
		})
	}
}

func TestPhaseString(t *testing.T) {
	assert.Equal(t, "Uploading", PhaseUpload.String())
	assert.Equal(t, "Downloading confirmations", PhaseDownload.String())
}

func TestStoreQSOSyncTime(t *testing.T) {
	s := newTestStore(t)
	ctx := t.Context()

	_, ok, err := s.LastQSOSync(ctx)
	require.NoError(t, err)
	assert.False(t, ok, "never synced")

	first := time.Date(2026, 11, 28, 10, 11, 12, 500, time.FixedZone("x", 3600))
	require.NoError(t, s.RecordQSOSync(ctx, first))
	second := utc(2026, 11, 28, 12, 0, 0)
	require.NoError(t, s.RecordQSOSync(ctx, second))

	got, ok, err := s.LastQSOSync(ctx)
	require.NoError(t, err)
	assert.True(t, ok)
	assert.Equal(t, second, got)
}

// Store records the QSO sync time for QSOSync.
var _ QSOSyncLog = (*Store)(nil)

// hookStore runs onUpdate before passing each Update to the Store.
type hookStore struct {
	logbook.Store
	onUpdate func()
}

func (h hookStore) Update(ctx context.Context, q logbook.QSO) error {
	if h.onUpdate != nil {
		h.onUpdate()
	}
	return h.Store.Update(ctx, q)
}

// failingSyncLog fails every RecordQSOSync with err.
type failingSyncLog struct {
	err error
}

func (f failingSyncLog) RecordQSOSync(context.Context, time.Time) error {
	return f.err
}

func TestQSOSyncMatchesProfileCallsign(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	q := withLoTW(syncQSO("K1ABC", utc(2025, 3, 1, 12, 0, 0)), "Y", "")
	q.StationCallsign = ""
	q.Fields = map[string]string{logbook.StationField: "home"}
	ids := addQSOs(t, lb, q)
	f.report = lotwReport(
		reportRec("STATION_CALLSIGN", "W1AW", "CALL", "K1ABC", "BAND", "20M", "MODE", "FT8",
			"QSO_DATE", "20250301", "TIME_ON", "1200", "QSLRDATE", "20261120"),
	)
	s := f.qsoSync(lb)
	s.Stations = []StationProfile{{Name: "home", Callsign: "W1AW"}}

	res, err := s.Run(t.Context(), nil)

	require.NoError(t, err)
	assert.Equal(t, 1, res.Confirmed)
	assert.Zero(t, res.Unmatched)
	assert.Equal(t, "Y", lotwOf(t, lb, ids[0]).Rcvd)
}

func TestQSOSyncCancelKeepsAcceptedMarks(t *testing.T) {
	smallBatches(t, 1)
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	ids := addQSOs(t, lb, syncQSO("K1A", utc(2025, 3, 1, 12, 0, 0)), syncQSO("K1B", utc(2025, 3, 1, 13, 0, 0)))
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	// LoTW has accepted the first file by the time its QSOs are marked.
	s := f.qsoSync(hookStore{Store: lb, onUpdate: cancel}, testCert(t, defaultSpec("W1AW")))

	res, err := s.Run(ctx, nil)

	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, 1, res.Uploaded)
	assert.Equal(t, [][]string{{"K1A"}}, f.uploaded())
	assert.Equal(t, "Y", lotwOf(t, lb, ids[0]).Sent, "accepted QSO stays marked sent")
	assert.Empty(t, lotwOf(t, lb, ids[1]).Sent)
}

func TestQSOSyncCancelKeepsConfirmations(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	start := utc(2025, 3, 1, 12, 0, 0)
	ids := addQSOs(t, lb,
		withLoTW(syncQSO("K1A", start), "Y", ""),
		withLoTW(syncQSO("K1B", start.Add(time.Hour)), "Y", ""),
	)
	f.report = lotwReport(
		reportRec("STATION_CALLSIGN", "W1AW", "CALL", "K1A", "BAND", "20M", "MODE", "FT8",
			"QSO_DATE", "20250301", "TIME_ON", "1200", "QSLRDATE", "20261120"),
		reportRec("STATION_CALLSIGN", "W1AW", "CALL", "K1B", "BAND", "20M", "MODE", "FT8",
			"QSO_DATE", "20250301", "TIME_ON", "1300", "QSLRDATE", "20261120"),
	)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	s := f.qsoSync(hookStore{Store: lb, onUpdate: cancel})

	_, err := s.Run(ctx, nil)

	require.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, "Y", lotwOf(t, lb, ids[0]).Rcvd)
	assert.Equal(t, "Y", lotwOf(t, lb, ids[1]).Rcvd, "saving continues after the cancel")
}

// editQSO changes the name and comment of the stored QSO with id.
func editQSO(t *testing.T, lb logbook.Store, id int64) {
	t.Helper()
	q, err := lb.Get(t.Context(), id)
	require.NoError(t, err)
	q.Name = "Edited"
	q.Comment = "edited during sync"
	require.NoError(t, lb.Update(t.Context(), q))
}

func TestQSOSyncKeepsEditsMadeDuringUpload(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	ids := addQSOs(t, lb, syncQSO("K1A", utc(2025, 3, 1, 12, 0, 0)))
	f.onUpload = func() { editQSO(t, lb, ids[0]) }
	s := f.qsoSync(lb, testCert(t, defaultSpec("W1AW")))
	s.Username, s.Password = "", ""

	_, err := s.Run(t.Context(), nil)

	require.NoError(t, err)
	got, err := lb.Get(t.Context(), ids[0])
	require.NoError(t, err)
	assert.Equal(t, "Edited", got.Name)
	assert.Equal(t, "edited during sync", got.Comment)
	assert.Equal(t, "Y", lotwOf(t, lb, ids[0]).Sent)
}

func TestQSOSyncKeepsEditsMadeDuringDownload(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	ids := addQSOs(t, lb, withLoTW(syncQSO("K1A", utc(2025, 3, 1, 12, 0, 0)), "Y", ""))
	f.report = lotwReport(
		reportRec("STATION_CALLSIGN", "W1AW", "CALL", "K1A", "BAND", "20M", "MODE", "FT8",
			"QSO_DATE", "20250301", "TIME_ON", "1200", "QSLRDATE", "20261120", "STATE", "MA"),
	)
	f.onReport = func() { editQSO(t, lb, ids[0]) }

	res, err := f.qsoSync(lb).Run(t.Context(), nil)

	require.NoError(t, err)
	assert.Equal(t, 1, res.Confirmed)
	got, err := lb.Get(t.Context(), ids[0])
	require.NoError(t, err)
	assert.Equal(t, "Edited", got.Name)
	assert.Equal(t, "edited during sync", got.Comment)
	assert.Equal(t, "MA", got.State)
	assert.Equal(t, "Y", lotwOf(t, lb, ids[0]).Rcvd)
}

func TestQSOSyncSkipsQSOsDeletedDuringSync(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	start := utc(2025, 3, 1, 12, 0, 0)
	ids := addQSOs(t, lb,
		syncQSO("K1A", start),
		withLoTW(syncQSO("K1B", start.Add(time.Hour)), "Y", ""),
	)
	f.report = lotwReport(
		reportRec("STATION_CALLSIGN", "W1AW", "CALL", "K1B", "BAND", "20M", "MODE", "FT8",
			"QSO_DATE", "20250301", "TIME_ON", "1300", "QSLRDATE", "20261120"),
	)
	f.onUpload = func() { require.NoError(t, lb.Delete(t.Context(), ids[0])) }
	f.onReport = func() { require.NoError(t, lb.Delete(t.Context(), ids[1])) }

	res, err := f.qsoSync(lb, testCert(t, defaultSpec("W1AW"))).Run(t.Context(), nil)

	require.NoError(t, err)
	assert.Zero(t, res.Confirmed)
}

func TestQSOSyncMarkedIgnoresUnrelatedRecords(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	start := utc(2025, 3, 1, 12, 0, 0)
	ids := addQSOs(t, lb,
		withLoTW(syncQSO("K1A", start), "Y", ""),
		withLoTW(syncQSO("K1OTHER", start), "Y", ""),
	)
	f.report = lotwReport(
		// Matches the marked QSO.
		reportRec("STATION_CALLSIGN", "W1AW", "CALL", "K1A", "BAND", "20M", "MODE", "FT8",
			"QSO_DATE", "20250301", "TIME_ON", "1200", "QSLRDATE", "20261120"),
		// Same pair as the marked QSO, but a different band.
		reportRec("STATION_CALLSIGN", "W1AW", "CALL", "K1A", "BAND", "40M", "MODE", "FT8",
			"QSO_DATE", "20250301", "TIME_ON", "1200", "QSLRDATE", "20261120"),
		// An unmarked QSO.
		reportRec("STATION_CALLSIGN", "W1AW", "CALL", "K1OTHER", "BAND", "20M", "MODE", "FT8",
			"QSO_DATE", "20250301", "TIME_ON", "1200", "QSLRDATE", "20261120"),
		// The call of the marked QSO, but from another station.
		reportRec("STATION_CALLSIGN", "W1AW/4", "CALL", "K1A", "BAND", "20M", "MODE", "FT8",
			"QSO_DATE", "20250301", "TIME_ON", "1200", "QSLRDATE", "20261120"),
	)

	res, err := f.qsoSync(lb).Run(t.Context(), []int64{ids[0]})

	require.NoError(t, err)
	assert.Equal(t, 1, res.Confirmed)
	assert.Equal(t, 1, res.Unmatched, "only records for a marked station and call count")
}

func TestQSOSyncRecordTimeFailureKeepsResult(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	ids := addQSOs(t, lb, syncQSO("K1A", utc(2025, 3, 1, 12, 0, 0)))
	s := f.qsoSync(lb, testCert(t, defaultSpec("W1AW")))
	failure := errors.New("disk full")
	s.SyncLog = failingSyncLog{err: failure}

	res, err := s.Run(t.Context(), nil)

	require.ErrorIs(t, err, failure)
	assert.Equal(t, 1, res.Uploaded)
	assert.Equal(t, ids, res.Processed, "the finished sync is still reported")
}

func TestQSOSyncLogsUnmatchedRecords(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	addQSOs(t, lb, withLoTW(syncQSO("K1A", utc(2025, 3, 1, 12, 0, 0)), "Y", ""))
	f.report = lotwReport(
		reportRec("STATION_CALLSIGN", "W1AW", "CALL", "N0PE", "BAND", "20M", "MODE", "FT8",
			"QSO_DATE", "20250301", "TIME_ON", "1200", "QSLRDATE", "20261120"),
	)
	var buf bytes.Buffer
	s := f.qsoSync(lb)
	s.Logger = slog.New(slog.NewTextHandler(&buf, nil))

	res, err := s.Run(t.Context(), nil)

	require.NoError(t, err)
	assert.Equal(t, 1, res.Unmatched)
	out := buf.String()
	assert.Contains(t, out, "level=INFO")
	assert.Contains(t, out, `msg="lotw confirmation matched no QSO"`)
	assert.Contains(t, out, "station_callsign=W1AW")
	assert.Contains(t, out, "call=N0PE")
	assert.Contains(t, out, "band=20M")
	assert.Contains(t, out, "mode=FT8")
	assert.Contains(t, out, "start=2025-03-01T12:00:00.000Z")
	assert.NotContains(t, out, "secret")
}

func TestQSOSyncNilLogger(t *testing.T) {
	lb := newSyncLogbook(t)
	f := newFakeLoTW(t)
	f.report = lotwReport(
		reportRec("STATION_CALLSIGN", "W1AW", "CALL", "N0PE", "BAND", "20M", "MODE", "FT8",
			"QSO_DATE", "20250301", "TIME_ON", "1200", "QSLRDATE", "20261120"),
	)
	addQSOs(t, lb, withLoTW(syncQSO("K1A", utc(2025, 3, 1, 12, 0, 0)), "Y", ""))

	res, err := f.qsoSync(lb).Run(t.Context(), nil)

	require.NoError(t, err)
	assert.Equal(t, 1, res.Unmatched)
}
