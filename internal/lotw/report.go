package lotw

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/jstewart/jstlogger/internal/adif"
)

// DefaultReportURL is the LoTW report of confirmed QSOs.
const DefaultReportURL = "https://lotw.arrl.org/lotwuser/lotwreport.adi"

// defaultReportTimeout bounds a report request made with the default
// client. LoTW can take minutes to build a large report.
const defaultReportTimeout = 5 * time.Minute

// DefaultReportMaxBytes caps the size of a downloaded report, so a
// misbehaving server cannot exhaust memory.
const DefaultReportMaxBytes = 256 << 20

// reportHeader starts every LoTW report.
const reportHeader = "ARRL Logbook of the World Status Report"

var (
	// ErrAuth reports a LoTW username or password that LoTW rejected.
	ErrAuth = errors.New("username or password incorrect")
	// ErrRateLimit reports that LoTW refused the request because too many
	// were made recently.
	ErrRateLimit = errors.New("page request limit reached; try again later")
	// ErrReportTooLarge reports a report longer than the client limit.
	ErrReportTooLarge = errors.New("report is larger than the size limit")
	// ErrRedirect reports a redirect that a request refused to follow.
	ErrRedirect = errors.New("redirect refused")
)

// ReportClient downloads LoTW reports of confirmed QSOs.
type ReportClient struct {
	// URL is the report address; empty means DefaultReportURL.
	URL string
	// Client makes the request. Nil means a client with a five-minute
	// timeout. The request never follows a redirect, whatever the client's
	// CheckRedirect, because the request URL holds the password.
	Client *http.Client
	// UserAgent is sent with the request; empty means "jstlogger".
	UserAgent string
	// MaxBytes is the longest report accepted; zero means
	// DefaultReportMaxBytes.
	MaxBytes int64
}

// ReportQuery selects the confirmations to download.
type ReportQuery struct {
	// Username is the LoTW website username.
	Username string
	// Password is the LoTW website password.
	Password string
	// QSLSince limits the report to QSOs confirmed on or after this date.
	// Zero means no limit.
	QSLSince time.Time
	// StartDate limits the report to QSOs made on or after this date.
	// Zero means no limit.
	StartDate time.Time
}

// ReportRecord is one confirmed QSO in a LoTW report. Strings are "" and
// numbers are 0 when the report leaves them out.
type ReportRecord struct {
	// StationCallsign is our upper-case callsign.
	StationCallsign string
	// Call is the upper-case contacted callsign.
	Call string
	// Band is the upper-case band, such as "20M".
	Band string
	// Mode is the upper-case mode as LoTW reports it.
	Mode string
	// Submode is the upper-case submode, when LoTW reports one.
	Submode string
	// Start is when the QSO started, in UTC.
	Start time.Time
	// QSLRDate is the day LoTW matched the QSO, at midnight UTC.
	QSLRDate time.Time
	// PropMode is the propagation mode, such as "SAT".
	PropMode string
	// SatName is the satellite name.
	SatName string
	// Gridsquare is the contacted station's locator as they uploaded it.
	Gridsquare string
	// State is the contacted station's state or province.
	State string
	// Cnty is the contacted station's county, as in "MA,Middlesex".
	Cnty string
	// CQZ is the contacted station's CQ zone.
	CQZ int
	// ITUZ is the contacted station's ITU zone.
	ITUZ int
	// DXCC is the contacted station's DXCC entity.
	DXCC int
}

// Fetch downloads the confirmed QSOs that match q. A rejected login
// returns an error wrapping ErrAuth, and a rate-limited request one
// wrapping ErrRateLimit. A network failure returns an error wrapping the
// *url.Error, with the password removed from its URL.
func (c ReportClient) Fetch(ctx context.Context, q ReportQuery) ([]ReportRecord, error) {
	recs, err := c.fetch(ctx, q)
	if err != nil {
		return nil, fmt.Errorf("lotw: report: %w", err)
	}
	return recs, nil
}

// fetch does the work of Fetch, returning unprefixed errors.
func (c ReportClient) fetch(ctx context.Context, q ReportQuery) ([]ReportRecord, error) {
	base := c.URL
	if base == "" {
		base = DefaultReportURL
	}
	u, err := url.Parse(base)
	if err != nil {
		return nil, fmt.Errorf("report URL: %w", err)
	}
	params := url.Values{
		"login":         {q.Username},
		"password":      {q.Password},
		"qso_query":     {"1"},
		"qso_qsl":       {"yes"},
		"qso_qsldetail": {"yes"},
		"qso_mydetail":  {"yes"},
	}
	if !q.QSLSince.IsZero() {
		params.Set("qso_qslsince", q.QSLSince.UTC().Format(time.DateOnly))
	}
	if !q.StartDate.IsZero() {
		params.Set("qso_startdate", q.StartDate.UTC().Format(time.DateOnly))
	}
	u.RawQuery = params.Encode()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, redactURL(err, base)
	}
	req.Header.Set("User-Agent", userAgent(c.UserAgent))
	resp, err := noRedirects(c.Client, defaultReportTimeout).Do(req)
	if err != nil {
		return nil, redactURL(err, base)
	}
	defer func() { _ = resp.Body.Close() }()

	limit := c.MaxBytes
	if limit == 0 {
		limit = DefaultReportMaxBytes
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}
	if int64(len(body)) > limit {
		return nil, ErrReportTooLarge
	}
	switch {
	case bytes.Contains(body, []byte("Username/password incorrect")):
		return nil, ErrAuth
	case bytes.Contains(body, []byte("Page Request Limit")):
		return nil, ErrRateLimit
	case resp.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	case !bytes.HasPrefix(bytes.TrimLeft(bytes.TrimPrefix(body, []byte("\xef\xbb\xbf")), " \t\r\n"), []byte(reportHeader)):
		return nil, errors.New("unexpected LoTW report")
	}
	return parseReport(body)
}

// noRedirects returns a copy of c that refuses every redirect, or, when c
// is nil, a new client with timeout that does. The copy shares c's
// Transport, so connections are still pooled, and c itself is left
// untouched.
func noRedirects(c *http.Client, timeout time.Duration) *http.Client {
	if c == nil {
		return &http.Client{Timeout: timeout, CheckRedirect: refuseRedirect}
	}
	cp := *c
	cp.CheckRedirect = refuseRedirect
	return &cp
}

// refuseRedirect is the CheckRedirect function of every LoTW request. It
// refuses every redirect, since LoTW does not redirect these requests and
// following one could send the password elsewhere.
func refuseRedirect(*http.Request, []*http.Request) error {
	return ErrRedirect
}

// redactURL replaces the URL in a *url.Error inside err with base, because
// the request URL holds the password.
func redactURL(err error, base string) error {
	if ue, ok := errors.AsType[*url.Error](err); ok {
		ue.URL = base
	}
	return err
}

// reportEOF is the length-less tag LoTW writes after the last record. It is
// not valid ADIF, so parseReport drops it and anything after it.
const reportEOF = "<APP_LOTW_EOF>"

// parseReport reads the confirmed QSOs from a report body.
func parseReport(body []byte) ([]ReportRecord, error) {
	if i := bytes.Index(bytes.ToUpper(body), []byte(reportEOF)); i >= 0 {
		body = body[:i]
	}
	file, err := adif.Parse(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	var out []ReportRecord
	for i, r := range file.Records {
		if rcvd, _ := r.Get("QSL_RCVD"); !strings.EqualFold(strings.TrimSpace(rcvd), "Y") {
			continue
		}
		rec, err := reportRecord(r)
		if err != nil {
			return nil, fmt.Errorf("record %d: %w", i+1, err)
		}
		out = append(out, rec)
	}
	return out, nil
}

// reportRecord converts one confirmed ADIF record.
func reportRecord(r adif.Record) (ReportRecord, error) {
	get := func(name string) string {
		v, _ := r.Get(name)
		return strings.TrimSpace(v)
	}
	upper := func(name string) string { return strings.ToUpper(get(name)) }
	num := func(name string) (int, error) {
		v := get(name)
		if v == "" {
			return 0, nil
		}
		n, err := strconv.Atoi(v)
		if err != nil {
			return 0, fmt.Errorf("invalid %s %q", name, v)
		}
		return n, nil
	}

	rec := ReportRecord{
		StationCallsign: upper("STATION_CALLSIGN"),
		Call:            upper("CALL"),
		Band:            upper("BAND"),
		Mode:            upper("MODE"),
		Submode:         upper("SUBMODE"),
		PropMode:        upper("PROP_MODE"),
		SatName:         get("SAT_NAME"),
		Gridsquare:      get("GRIDSQUARE"),
		State:           get("STATE"),
		Cnty:            get("CNTY"),
	}
	date, timeOn := get("QSO_DATE"), get("TIME_ON")
	layout := "20060102 1504"
	if len(timeOn) == 6 {
		layout = "20060102 150405"
	}
	start, err := time.Parse(layout, date+" "+timeOn)
	if err != nil {
		return ReportRecord{}, fmt.Errorf("invalid QSO_DATE %q or TIME_ON %q", date, timeOn)
	}
	rec.Start = start
	if v := get("QSLRDATE"); v != "" {
		if rec.QSLRDate, err = time.Parse("20060102", v); err != nil {
			return ReportRecord{}, fmt.Errorf("invalid QSLRDATE %q", v)
		}
	}
	if rec.CQZ, err = num("CQZ"); err != nil {
		return ReportRecord{}, err
	}
	if rec.ITUZ, err = num("ITUZ"); err != nil {
		return ReportRecord{}, err
	}
	if rec.DXCC, err = num("DXCC"); err != nil {
		return ReportRecord{}, err
	}
	return rec, nil
}
