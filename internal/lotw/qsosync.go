package lotw

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jstewart/jstlogger/internal/logbook"
)

// StationProfile describes one of our configured stations. A QSO sync
// uses it for station details that a QSO does not record itself.
type StationProfile struct {
	// Name identifies the profile. A QSO names its profile in the
	// logbook.StationField field.
	Name string
	// Callsign is the station callsign.
	Callsign string
	// DXCC is the DXCC entity of the station, 0 if unknown.
	DXCC int
	// Grid is the Maidenhead locator of the station.
	Grid string
	// CQZ is the CQ zone, 0 if unknown.
	CQZ int
	// ITUZ is the ITU zone, 0 if unknown.
	ITUZ int
	// IOTA is the IOTA reference, such as "NA-001".
	IOTA string
	// State is the state, province, prefecture or oblast code.
	State string
	// County is the county or municipality.
	County string
}

// Phase is a stage of a QSO sync.
type Phase int

// The phases of a QSO sync, in the order they run.
const (
	// PhaseUpload signs and uploads pending QSOs.
	PhaseUpload Phase = iota + 1
	// PhaseDownload downloads and applies confirmations.
	PhaseDownload
)

// String returns the phase as a status line verb.
func (p Phase) String() string {
	switch p {
	case PhaseUpload:
		return "Uploading"
	case PhaseDownload:
		return "Downloading confirmations"
	default:
		return fmt.Sprintf("Phase(%d)", int(p))
	}
}

// Progress reports how far a QSO sync has got. In PhaseUpload, Done of
// Total QSOs have been uploaded. In PhaseDownload both are 0.
type Progress struct {
	// Phase is the stage the sync is in.
	Phase Phase
	// Done is how many QSOs the phase has finished.
	Done int
	// Total is how many QSOs the phase will handle.
	Total int
}

// QSOSyncLog records when QSOs were last synced with LoTW. Store
// implements it.
type QSOSyncLog interface {
	// RecordQSOSync stores t as the time of the last sync.
	RecordQSOSync(ctx context.Context, t time.Time) error
}

// QSOSync uploads pending QSOs to LoTW and downloads their confirmations.
// The zero values of Uploader and Reports talk to the real LoTW.
type QSOSync struct {
	// Store is the logbook to sync.
	Store logbook.Store
	// Certs are the certificates that sign uploads.
	Certs []Cert
	// Stations supply the station details that a QSO does not record.
	Stations []StationProfile
	// Username is the LoTW website username. Confirmations are only
	// downloaded when both Username and Password are set.
	Username string
	// Password is the LoTW website password.
	Password string
	// Uploader posts signed files to LoTW.
	Uploader Uploader
	// Reports downloads confirmations from LoTW.
	Reports ReportClient
	// Ident names the program in uploaded files, such as
	// "jstlogger 1.2.3".
	Ident string
	// Now returns the current time; nil means time.Now.
	Now func() time.Time
	// Progress is called as the sync advances, from the goroutine that
	// calls Run. It may be nil.
	Progress func(Progress)
	// SyncLog records the time of each sync that finishes without error.
	// It may be nil.
	SyncLog QSOSyncLog
	// Logger receives a line for each report record that matches no QSO.
	// Nil discards them.
	Logger *slog.Logger
}

// QSOSyncResult is the outcome of a QSO sync.
type QSOSyncResult struct {
	// Uploaded is how many QSOs LoTW accepted.
	Uploaded int
	// Skipped counts the pending QSOs that could not be uploaded, by
	// reason.
	Skipped map[SkipReason]int
	// Confirmed is how many QSOs became confirmed or got a new received
	// date from the report.
	Confirmed int
	// Unmatched is how many report records matched no QSO. A sync of
	// marked QSOs only counts the records whose station callsign and call
	// are those of a marked QSO.
	Unmatched int
	// DownloadSkipped is true when confirmations were not downloaded
	// because no LoTW username or password is set.
	DownloadSkipped bool
	// Processed holds the IDs of the QSOs that no longer need syncing:
	// those uploaded and those already sent or ignored. Skipped QSOs are
	// left out. It is only set when the sync finishes without error.
	Processed []int64
}

// Summary describes the result in one line, such as "312 uploaded, 9
// skipped (no certificate), 41 confirmed, 2 unmatched".
func (r QSOSyncResult) Summary() string {
	var parts []string
	reasons := slices.Sorted(maps.Keys(r.Skipped))
	reasons = slices.DeleteFunc(reasons, func(reason SkipReason) bool { return r.Skipped[reason] <= 0 })
	skipped := 0
	for _, reason := range reasons {
		skipped += r.Skipped[reason]
	}

	if r.Uploaded == 0 && skipped == 0 {
		parts = append(parts, "Nothing to upload")
	} else {
		parts = append(parts, fmt.Sprintf("%d uploaded", r.Uploaded))
	}
	switch len(reasons) {
	case 0:
	case 1:
		parts = append(parts, fmt.Sprintf("%d skipped (%s)", skipped, reasons[0]))
	default:
		details := make([]string, len(reasons))
		for i, reason := range reasons {
			details[i] = fmt.Sprintf("%d %s", r.Skipped[reason], reason)
		}
		parts = append(parts, fmt.Sprintf("%d skipped (%s)", skipped, strings.Join(details, ", ")))
	}
	if r.DownloadSkipped {
		return strings.Join(parts, ", ") + "; confirmations not downloaded (no LoTW login)"
	}
	parts = append(parts, fmt.Sprintf("%d confirmed", r.Confirmed))
	if r.Unmatched > 0 {
		parts = append(parts, fmt.Sprintf("%d unmatched", r.Unmatched))
	}
	return strings.Join(parts, ", ")
}

// pendingSent holds the LoTW sent statuses of a QSO that still needs
// uploading.
var pendingSent = []string{"", "N", "R", "Q"}

// Pending returns how many QSOs need uploading to LoTW. A nil ids counts
// the whole logbook, and otherwise only the QSOs with those IDs count.
func (s QSOSync) Pending(ctx context.Context, ids []int64) (int, error) {
	qsos, err := s.load(ctx, ids)
	if err != nil {
		return 0, err
	}
	n := 0
	for _, q := range qsos {
		if isPending(q) {
			n++
		}
	}
	return n, nil
}

// upload is a pending QSO with the certificate that signs it.
type upload struct {
	// index is the position of the QSO in the loaded QSOs.
	index int
	// contact is the QSO as signed.
	contact Contact
}

// certUploads are the uploads signed with one certificate.
type certUploads struct {
	cert    Cert
	uploads []upload
}

// Run syncs QSOs with LoTW. A nil ids syncs the whole logbook, and
// otherwise only the QSOs with those IDs are synced. Run first uploads the
// pending QSOs, in files of at most MaxContactsPerFile QSOs, and marks
// each accepted QSO sent. It then downloads the confirmations and applies
// them to the QSOs that match.
//
// Each change is applied to the QSO as it is stored at that moment, so
// edits made while the sync runs are kept. A QSO deleted meanwhile is left
// alone.
//
// A rejected upload, a failed download or a cancelled ctx stops the sync.
// Run then returns the result so far with the error. The QSOs of files
// already accepted stay marked sent, even when ctx is cancelled while they
// are being marked. Confirmations that were downloaded are saved in the
// same way.
//
// When recording the sync time fails, Run returns the full result of the
// finished sync with the error.
func (s QSOSync) Run(ctx context.Context, ids []int64) (QSOSyncResult, error) {
	res := QSOSyncResult{Skipped: map[SkipReason]int{}}
	qsos, err := s.load(ctx, ids)
	if err != nil {
		return res, err
	}
	now := s.now()

	skipped := make([]bool, len(qsos))
	groups := s.plan(qsos, now, skipped, res.Skipped)
	if err := s.upload(ctx, qsos, groups, now, &res); err != nil {
		return res, err
	}

	if s.Username == "" || s.Password == "" {
		res.DownloadSkipped = true
	} else if len(qsos) > 0 {
		if err := s.download(ctx, qsos, ids == nil, &res); err != nil {
			return res, err
		}
	}

	for i, q := range qsos {
		if !skipped[i] {
			res.Processed = append(res.Processed, q.ID)
		}
	}
	if s.SyncLog != nil {
		if err := s.SyncLog.RecordQSOSync(ctx, now); err != nil {
			return res, fmt.Errorf("record LoTW sync time: %w", err)
		}
	}
	return res, nil
}

// persistTimeout bounds the saving of changes that must outlive a
// cancelled sync.
const persistTimeout = 30 * time.Second

// persistContext returns a context for saving changes that must not be
// lost when ctx is cancelled. It keeps the values of ctx but not its
// cancellation, and times out after persistTimeout.
func persistContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), persistTimeout)
}

// modify reads the stored QSO with id, applies change to it, and stores
// it again when change reports a change. It returns false without error
// when the QSO no longer exists.
func (s QSOSync) modify(ctx context.Context, id int64, change func(*logbook.QSO) bool) (bool, error) {
	q, err := s.Store.Get(ctx, id)
	if errors.Is(err, logbook.ErrNotFound) {
		// The QSO was deleted while the sync ran, so there is nothing to
		// change.
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !change(&q) {
		return true, nil
	}
	if err := s.Store.Update(ctx, q); err != nil {
		if errors.Is(err, logbook.ErrNotFound) {
			// The QSO was deleted after it was read, so there is nothing
			// left to change.
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// logger returns the Logger, or a logger that discards everything.
func (s QSOSync) logger() *slog.Logger {
	if s.Logger != nil {
		return s.Logger
	}
	return slog.New(slog.DiscardHandler)
}

// now returns the current time.
func (s QSOSync) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

// report calls the Progress callback when there is one.
func (s QSOSync) report(p Progress) {
	if s.Progress != nil {
		s.Progress(p)
	}
}

// load returns the QSOs to sync, oldest first. A nil ids loads the whole
// logbook. A non-nil but empty ids loads nothing.
func (s QSOSync) load(ctx context.Context, ids []int64) ([]logbook.QSO, error) {
	if ids != nil && len(ids) == 0 {
		return nil, nil
	}
	var qsos []logbook.QSO
	if err := s.Store.Each(ctx, logbook.Filter{IDs: ids}, func(q logbook.QSO) error {
		qsos = append(qsos, q)
		return nil
	}); err != nil {
		return nil, fmt.Errorf("load QSOs: %w", err)
	}
	return qsos, nil
}

// isPending reports whether q needs uploading: it has no LoTW status, or
// its LoTW sent status is empty, N, R or Q.
func isPending(q logbook.QSO) bool {
	for _, c := range q.Confirmations {
		if c.Service == logbook.ServiceLoTW {
			return slices.Contains(pendingSent, strings.ToUpper(strings.TrimSpace(c.Sent)))
		}
	}
	return true
}

// plan picks a certificate for each pending QSO and groups the QSOs by
// certificate, in the order each certificate is first used. A QSO that
// cannot be uploaded is marked in skipped and counted in counts.
func (s QSOSync) plan(qsos []logbook.QSO, now time.Time, skipped []bool, counts map[SkipReason]int) []*certUploads {
	var groups []*certUploads
	byCert := map[string]*certUploads{}
	for i, q := range qsos {
		if !isPending(q) {
			continue
		}
		station := s.stationData(q)
		reason := SkipReason(0)
		var cert Cert
		if strings.TrimSpace(q.Call) == "" || !logbook.IsBand(strings.TrimSpace(q.Band)) || LoTWMode(q.Mode, q.Submode) == "" {
			reason = SkipMode
		} else if c, r, ok := SelectCert(s.Certs, station.Call, station.DXCC, q.StartUTC, now); ok {
			cert = c
		} else {
			reason = r
		}
		if reason != 0 {
			skipped[i] = true
			counts[reason]++
			continue
		}
		key := certKey(cert)
		g, ok := byCert[key]
		if !ok {
			g = &certUploads{cert: cert}
			byCert[key] = g
			groups = append(groups, g)
		}
		g.uploads = append(g.uploads, upload{index: i, contact: contactOf(q, station)})
	}
	return groups
}

// certKey identifies a certificate by its file and serial number.
func certKey(c Cert) string {
	serial := ""
	if c.X509 != nil && c.X509.SerialNumber != nil {
		serial = c.X509.SerialNumber.String()
	}
	return c.Path + "\x00" + serial
}

// contactOf returns the contact to sign for q.
func contactOf(q logbook.QSO, station StationData) Contact {
	c := Contact{
		Station:  station,
		Call:     q.Call,
		Band:     q.Band,
		Mode:     q.Mode,
		Submode:  q.Submode,
		PropMode: q.Fields["PROP_MODE"],
		SatName:  q.Fields["SAT_NAME"],
		BandRx:   q.Fields["BAND_RX"],
		Start:    q.StartUTC,
	}
	if q.FreqHz.Valid {
		c.FreqHz = q.FreqHz.V
	}
	if q.FreqRxHz.Valid {
		c.FreqRxHz = q.FreqRxHz.V
	}
	return c
}

// stationData returns our station details for q. Each detail comes from
// the QSO when it records one, and otherwise from the station profile of
// the QSO.
func (s QSOSync) stationData(q logbook.QSO) StationData {
	p := s.profileFor(q)
	text := func(qsoValue, profileValue string) string {
		if v := strings.TrimSpace(qsoValue); v != "" {
			return v
		}
		return strings.TrimSpace(profileValue)
	}
	number := func(field string, profileValue int) int {
		if n, err := strconv.Atoi(strings.TrimSpace(q.Fields[field])); err == nil && n > 0 {
			return n
		}
		return profileValue
	}
	return StationData{
		Call:   strings.ToUpper(text(q.StationCallsign, p.Callsign)),
		DXCC:   number("MY_DXCC", p.DXCC),
		Grid:   text(q.MyGridsquare, p.Grid),
		CQZ:    number("MY_CQ_ZONE", p.CQZ),
		ITUZ:   number("MY_ITU_ZONE", p.ITUZ),
		IOTA:   text(q.Fields["MY_IOTA"], p.IOTA),
		State:  text(q.Fields["MY_STATE"], p.State),
		County: text(q.Fields["MY_CNTY"], p.County),
	}
}

// profileFor returns the station profile named by q, or else the first
// profile with the station callsign of q. It returns the zero profile when
// neither exists.
func (s QSOSync) profileFor(q logbook.QSO) StationProfile {
	if name := q.Fields[logbook.StationField]; name != "" {
		for _, p := range s.Stations {
			if p.Name == name {
				return p
			}
		}
	}
	call := strings.TrimSpace(q.StationCallsign)
	for _, p := range s.Stations {
		if call != "" && strings.EqualFold(strings.TrimSpace(p.Callsign), call) {
			return p
		}
	}
	return StationProfile{}
}

// upload signs and uploads the planned QSOs, marking each QSO of an
// accepted file as sent today.
func (s QSOSync) upload(ctx context.Context, qsos []logbook.QSO, groups []*certUploads, now time.Time, res *QSOSyncResult) error {
	total := 0
	for _, g := range groups {
		total += len(g.uploads)
	}
	if total == 0 {
		return nil
	}
	today := midnightUTC(now)
	s.report(Progress{Phase: PhaseUpload, Total: total})
	for _, g := range groups {
		for batch := range slices.Chunk(g.uploads, max(MaxContactsPerFile, 1)) {
			if err := ctx.Err(); err != nil {
				return fmt.Errorf("sync with LoTW: %w", err)
			}
			contacts := make([]Contact, len(batch))
			for i, u := range batch {
				contacts[i] = u.contact
			}
			// BuildTQ8 and Upload say what failed, so their errors are
			// returned as they are.
			data, err := BuildTQ8(g.cert, s.Ident, contacts)
			if err != nil {
				return err
			}
			if err := s.Uploader.Upload(ctx, g.cert.Callsign, data); err != nil {
				return err
			}
			if err := s.markBatchSent(ctx, qsos, batch, today, res); err != nil {
				return err
			}
			s.report(Progress{Phase: PhaseUpload, Done: res.Uploaded, Total: total})
		}
	}
	return nil
}

// markBatchSent marks the QSOs of an accepted batch sent on today, both in
// qsos and in the store. LoTW has the batch, so the marks are saved even
// when ctx is cancelled.
func (s QSOSync) markBatchSent(ctx context.Context, qsos []logbook.QSO, batch []upload, today time.Time, res *QSOSyncResult) error {
	saveCtx, cancel := persistContext(ctx)
	defer cancel()
	for _, u := range batch {
		q := &qsos[u.index]
		markSent(q, today)
		if _, err := s.modify(saveCtx, q.ID, func(fresh *logbook.QSO) bool {
			markSent(fresh, today)
			return true
		}); err != nil {
			return fmt.Errorf("mark QSO %d sent to LoTW: %w", q.ID, err)
		}
		res.Uploaded++
	}
	return nil
}

// midnightUTC returns the start of the UTC day of t.
func midnightUTC(t time.Time) time.Time {
	y, m, d := t.UTC().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// lotwConfirmation returns the LoTW status of q, adding an empty one when
// q has none.
func lotwConfirmation(q *logbook.QSO) *logbook.Confirmation {
	for i := range q.Confirmations {
		if q.Confirmations[i].Service == logbook.ServiceLoTW {
			return &q.Confirmations[i]
		}
	}
	q.Confirmations = append(q.Confirmations, logbook.Confirmation{Service: logbook.ServiceLoTW})
	return &q.Confirmations[len(q.Confirmations)-1]
}

// markSent records q as sent to LoTW on day, keeping its received status.
func markSent(q *logbook.QSO, day time.Time) {
	c := lotwConfirmation(q)
	c.Sent = "Y"
	c.SentDate = sql.Null[time.Time]{V: day, Valid: true}
}

// download fetches the LoTW report and applies each confirmation to the
// QSO it matches among qsos. A global sync asks for the confirmations
// received since the latest LoTW received date in qsos. Otherwise it asks
// for the QSOs made since the earliest start time in qsos.
func (s QSOSync) download(ctx context.Context, qsos []logbook.QSO, global bool, res *QSOSyncResult) error {
	query := ReportQuery{Username: s.Username, Password: s.Password}
	if global {
		query.QSLSince = latestLoTWReceived(qsos)
	} else {
		query.StartDate = midnightUTC(earliestStart(qsos))
	}
	s.report(Progress{Phase: PhaseDownload})
	recs, err := s.Reports.Fetch(ctx, query)
	if err != nil {
		// Fetch says what failed, so its error is returned as it is.
		return err
	}

	// Match on the station callsign each QSO was uploaded with, which may
	// come from its station profile.
	matchable := make([]logbook.QSO, len(qsos))
	byCall := map[string][]int{}
	pairs := map[[2]string]bool{}
	for i, q := range qsos {
		q.StationCallsign = s.stationData(q).Call
		matchable[i] = q
		call := strings.ToUpper(strings.TrimSpace(q.Call))
		byCall[call] = append(byCall[call], i)
		pairs[[2]string{q.StationCallsign, call}] = true
	}
	matches := map[int][]ReportRecord{}
	for _, rec := range recs {
		candidates := byCall[rec.Call]
		subset := make([]logbook.QSO, len(candidates))
		for j, i := range candidates {
			subset[j] = matchable[i]
		}
		j, ok := Match(rec, subset)
		if !ok {
			// A marked sync only counts records for the station and call
			// of a marked QSO. Others confirm QSOs outside the sync.
			if global || pairs[[2]string{rec.StationCallsign, rec.Call}] {
				res.Unmatched++
				s.logger().Info("lotw confirmation matched no QSO",
					"station_callsign", rec.StationCallsign, "call", rec.Call,
					"band", rec.Band, "mode", rec.Mode, "start", rec.Start)
			}
			continue
		}
		i := candidates[j]
		matches[i] = append(matches[i], rec)
	}

	if err := ctx.Err(); err != nil {
		return fmt.Errorf("sync with LoTW: %w", err)
	}
	// The confirmations are downloaded, so they are saved even when ctx is
	// cancelled.
	saveCtx, cancel := persistContext(ctx)
	defer cancel()
	for _, i := range slices.Sorted(maps.Keys(matches)) {
		confirmed := false
		exists, err := s.modify(saveCtx, qsos[i].ID, func(q *logbook.QSO) bool {
			changed := false
			for _, rec := range matches[i] {
				didChange, didConfirm := applyMatch(q, rec)
				changed = changed || didChange
				confirmed = confirmed || didConfirm
			}
			return changed
		})
		if err != nil {
			return fmt.Errorf("save LoTW confirmation of QSO %d: %w", qsos[i].ID, err)
		}
		if exists && confirmed {
			res.Confirmed++
		}
	}
	if err := ctx.Err(); err != nil {
		return fmt.Errorf("sync with LoTW: %w", err)
	}
	return nil
}

// latestLoTWReceived returns the latest LoTW received date in qsos, or the
// zero time when there is none.
func latestLoTWReceived(qsos []logbook.QSO) time.Time {
	var latest time.Time
	for _, q := range qsos {
		for _, c := range q.Confirmations {
			if c.Service == logbook.ServiceLoTW && c.RcvdDate.Valid && c.RcvdDate.V.After(latest) {
				latest = c.RcvdDate.V
			}
		}
	}
	if latest.IsZero() {
		return latest
	}
	return midnightUTC(latest)
}

// earliestStart returns the earliest start time in qsos, which must not be
// empty.
func earliestStart(qsos []logbook.QSO) time.Time {
	earliest := qsos[0].StartUTC
	for _, q := range qsos[1:] {
		if q.StartUTC.Before(earliest) {
			earliest = q.StartUTC
		}
	}
	return earliest
}

// applyMatch applies the confirmation rec to q. It marks q received on the
// LoTW match date, and sent if it was not. It also copies the grid, state,
// county, zones and DXCC entity of rec into the fields of q that are
// empty. It reports whether q changed, and whether it was newly confirmed
// or got a new received date.
func applyMatch(q *logbook.QSO, rec ReportRecord) (changed, confirmed bool) {
	c := lotwConfirmation(q)
	before := *c
	if c.Rcvd != "Y" {
		c.Rcvd = "Y"
		confirmed = true
	}
	if !rec.QSLRDate.IsZero() {
		day := midnightUTC(rec.QSLRDate)
		if !c.RcvdDate.Valid || !c.RcvdDate.V.Equal(day) {
			c.RcvdDate = sql.Null[time.Time]{V: day, Valid: true}
			confirmed = true
		}
	}
	if c.Sent != "Y" {
		c.Sent = "Y"
	}
	changed = *c != before

	fillText := func(dst *string, v string) {
		if strings.TrimSpace(*dst) == "" && v != "" {
			*dst = v
			changed = true
		}
	}
	fillInt := func(dst *sql.Null[int], v int) {
		if !dst.Valid && v > 0 {
			*dst = sql.Null[int]{V: v, Valid: true}
			changed = true
		}
	}
	fillText(&q.Gridsquare, strings.ToUpper(rec.Gridsquare))
	fillText(&q.State, rec.State)
	fillText(&q.Cnty, rec.Cnty)
	fillInt(&q.CQZ, rec.CQZ)
	fillInt(&q.ITUZ, rec.ITUZ)
	fillInt(&q.DXCC, rec.DXCC)
	return changed, confirmed
}
