package main

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jstewart/jstlogger/internal/config"
	"github.com/jstewart/jstlogger/internal/logbook"
	"github.com/jstewart/jstlogger/internal/lotw"
	"github.com/jstewart/jstlogger/internal/tui"
	"github.com/jstewart/jstlogger/internal/useragent"
)

// lotwFeedURL is the address of the LoTW activity feed. Tests replace it.
var lotwFeedURL = lotw.DefaultURL

// lotwDownloadTimeout bounds one download of the LoTW activity feed, which
// is several megabytes.
const lotwDownloadTimeout = 2 * time.Minute

// newLoTWSyncer returns a syncer downloading the LoTW activity feed into
// store, through transport.
func newLoTWSyncer(store *lotw.Store, transport http.RoundTripper) *lotw.Syncer {
	return &lotw.Syncer{
		Store:  store,
		Client: &http.Client{Timeout: lotwDownloadTimeout, Transport: transport},
		URL:    lotwFeedURL,
	}
}

// runLoTWSync opens the session's logbook, downloads the LoTW activity feed
// into it whether or not the stored copy is fresh, prints a summary to
// stdout, and closes the logbook. This is the --sync-lotw mode.
func runLoTWSync(ctx context.Context, session config.Session, stdout, stderr io.Writer) error {
	store, err := openLogbook(ctx, session, stderr)
	if err != nil {
		return err
	}
	res, err := newLoTWSyncer(lotw.NewStore(store.DB()), newTransport()).Sync(ctx)
	if err != nil {
		err = fmt.Errorf("syncing LoTW: %w", err)
	} else if _, werr := fmt.Fprintln(stdout, lotwSummary(res)); werr != nil {
		err = fmt.Errorf("syncing LoTW: %w", werr)
	}
	if cerr := store.Close(); cerr != nil {
		err = errors.Join(err, fmt.Errorf("closing logbook: %w", cerr))
	}
	return err
}

// lotwSummary describes a completed sync in one line.
func lotwSummary(res lotw.Result) string {
	if res.NotModified {
		return "LoTW: feed unchanged"
	}
	s := fmt.Sprintf("LoTW: %d %s", res.Users, plural(res.Users, "user", "users"))
	if res.Skipped > 0 {
		s += fmt.Sprintf(" (%d %s skipped)", res.Skipped, plural(res.Skipped, "row", "rows"))
	}
	return s
}

// plural returns one when n is 1 and many otherwise.
func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

// syncLoTWInBackground syncs the LoTW activity feed when the stored copy is
// older than lotw.MaxAge, logs the outcome to logger, and sends it to the UI
// with send. Nothing is sent when no sync was needed, or when ctx was
// canceled because the UI exited.
func syncLoTWInBackground(ctx context.Context, s *lotw.Syncer, logger *slog.Logger, send func(tea.Msg)) {
	res, synced, err := s.SyncIfStale(ctx, lotw.MaxAge)
	switch {
	case err != nil && ctx.Err() != nil && errors.Is(err, context.Canceled):
		logger.Info("lotw sync canceled")
		return
	case err != nil:
		logger.Error("lotw sync", "err", err)
	case !synced:
		logger.Debug("lotw sync not needed")
		return
	default:
		logger.Info("lotw sync", "users", res.Users, "skipped", res.Skipped, "not_modified", res.NotModified)
	}
	send(tui.LoTWSynced{Err: err})
}

// lotwUploadURL and lotwReportURL are where the QSO sync uploads QSOs and
// downloads confirmations. Empty means the real LoTW. Tests replace them.
var (
	lotwUploadURL string
	lotwReportURL string
)

// errLoTWNotConfigured is the error of --sync-lotw-qsos without a [lotw]
// table.
var errLoTWNotConfigured = errors.New("LoTW is not configured: set [lotw] in the config")

// newLoTWQSOSync returns the QSO sync that cfg sets up for the logbook db,
// logging to logger. The sync reads and writes QSOs through qsos, which is
// db itself or a wrapper around it. It also returns any error loading the
// certificates, in which case the sync has none.
func newLoTWQSOSync(cfg config.Config, getenv func(string) string, db *logbook.SQLiteStore, qsos logbook.Store, logger *slog.Logger) (lotw.QSOSync, error) {
	agent := useragent.String(version)
	s := lotw.QSOSync{
		Store:    qsos,
		Stations: lotwStations(cfg.Stations),
		Username: cfg.LoTW.Username,
		Password: cfg.LoTW.Password,
		Uploader: lotw.Uploader{URL: lotwUploadURL, UserAgent: agent},
		Reports:  lotw.ReportClient{URL: lotwReportURL, UserAgent: agent},
		Ident:    "jstlogger " + version,
		SyncLog:  lotw.NewStore(db.DB()),
		Logger:   logger,
	}
	certs, err := loadLoTWCerts(cfg.LoTW, getenv)
	s.Certs = certs
	return s, err
}

// loadLoTWCerts loads the certificates that l names and those in the
// default certificate directory.
func loadLoTWCerts(l config.LoTW, getenv func(string) string) ([]lotw.Cert, error) {
	paths, err := l.CertificatePaths(getenv)
	if err != nil {
		return nil, fmt.Errorf("load LoTW certificates: %w", err)
	}
	dir, err := config.DefaultLoTWCertDir(getenv)
	if err != nil {
		return nil, fmt.Errorf("load LoTW certificates: %w", err)
	}
	certs, err := lotw.LoadCerts(paths, dir)
	if err != nil {
		return nil, fmt.Errorf("load LoTW certificates: %w", err)
	}
	return certs, nil
}

// lotwStations returns the configured stations as LoTW station profiles,
// in key order. Each profile is named as a QSO names its station.
func lotwStations(stations map[string]config.Station) []lotw.StationProfile {
	profiles := make([]lotw.StationProfile, 0, len(stations))
	for _, key := range slices.Sorted(maps.Keys(stations)) {
		st := stations[key]
		profiles = append(profiles, lotw.StationProfile{
			Name:     cmp.Or(st.Name, key),
			Callsign: st.Callsign,
			DXCC:     st.DXCC,
			Grid:     st.Gridsquare,
			CQZ:      st.CQZone,
			ITUZ:     st.ITUZone,
			IOTA:     st.IOTAReference,
			State:    st.State,
			County:   st.County,
		})
	}
	return profiles
}

// lotwQSOSyncer is the LoTW syncer of the TUI. A sync whose certificates
// failed to load reports that error, certErr, instead of running.
type lotwQSOSyncer struct {
	sync    lotw.QSOSync
	log     *lotw.Store
	certErr error
}

// newLoTWQSOSyncer returns the TUI LoTW syncer that cfg sets up for the
// logbook db, writing QSOs through qsos as newLoTWQSOSync does. A
// certificate that fails to load does not stop the TUI: the error is
// logged to logger, and each sync reports it.
func newLoTWQSOSyncer(cfg config.Config, getenv func(string) string, db *logbook.SQLiteStore, qsos logbook.Store, logger *slog.Logger) tui.LoTWSyncer {
	s, err := newLoTWQSOSync(cfg, getenv, db, qsos, logger)
	if err != nil {
		logger.Warn("lotw certificates", "err", err)
	}
	return lotwQSOSyncer{sync: s, log: lotw.NewStore(db.DB()), certErr: err}
}

// Pending returns how many of the QSOs need uploading.
func (s lotwQSOSyncer) Pending(ctx context.Context, ids []int64) (int, error) {
	if s.certErr != nil {
		return 0, s.certErr
	}
	return s.sync.Pending(ctx, ids)
}

// LastSync returns when QSOs were last synced, and false if they never
// were.
func (s lotwQSOSyncer) LastSync(ctx context.Context) (time.Time, bool, error) {
	return s.log.LastQSOSync(ctx)
}

// Run syncs the QSOs, calling progress as the sync advances.
func (s lotwQSOSyncer) Run(ctx context.Context, ids []int64, progress func(lotw.Progress)) (lotw.QSOSyncResult, error) {
	if s.certErr != nil {
		return lotw.QSOSyncResult{}, s.certErr
	}
	q := s.sync
	q.Progress = progress
	return q.Run(ctx, ids)
}

// runLoTWQSOSync opens the session's logbook, uploads its pending QSOs to
// LoTW and downloads their confirmations, prints a summary to stdout, and
// closes the logbook. The sync logs to stderr. This is the
// --sync-lotw-qsos mode.
func runLoTWQSOSync(ctx context.Context, session config.Session, getenv func(string) string, stdout, stderr io.Writer) error {
	if !session.Config.LoTW.Configured() {
		return errLoTWNotConfigured
	}
	store, err := openLogbook(ctx, session, stderr)
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewTextHandler(stderr, nil))
	s, err := newLoTWQSOSync(session.Config, getenv, store, store, logger)
	if err == nil {
		var res lotw.QSOSyncResult
		if res, err = s.Run(ctx, nil); err != nil {
			err = fmt.Errorf("syncing QSOs with LoTW: %w", err)
		} else if _, werr := fmt.Fprintln(stdout, "LoTW: "+res.Summary()); werr != nil {
			err = fmt.Errorf("syncing QSOs with LoTW: %w", werr)
		}
	}
	if cerr := store.Close(); cerr != nil {
		err = errors.Join(err, fmt.Errorf("closing logbook: %w", cerr))
	}
	return err
}
