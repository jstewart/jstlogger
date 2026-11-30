package logbook

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fixtureQSOs are the QSOs every testdata/schema-*.sql fixture holds, keyed
// by ID, as the store must read them back after upgrading. A new fixture
// must contain these rows, in its release's schema, and may add more.
func fixtureQSOs(t *testing.T) map[int64]QSO {
	t.Helper()
	ts := func(s string) time.Time {
		v, err := time.Parse(time.RFC3339, s)
		require.NoError(t, err)
		return v
	}
	return map[int64]QSO{
		1: {
			ID:              1,
			UUID:            "6f1c2a9e-1b2c-4d3e-8f40-5a6b7c8d9e01",
			StartUTC:        ts("2026-10-28T14:42:17Z"),
			EndUTC:          valid(ts("2026-10-28T14:45:17Z")),
			Call:            "K1ABC",
			StationCallsign: "N0CALL",
			Operator:        "W1OP",
			FreqHz:          valid[int64](14_074_000),
			FreqRxHz:        valid[int64](14_075_000),
			Band:            "20m",
			Mode:            "MFSK",
			Submode:         "FT4",
			RSTSent:         "-10",
			RSTRcvd:         "-12",
			TxPwr:           valid(100.0),
			Name:            "Alice",
			QTH:             "Boston",
			Gridsquare:      "FN42AA",
			MyGridsquare:    "FN31PR",
			DXCC:            valid(291),
			Country:         "United States",
			Cont:            "NA",
			CQZ:             valid(5),
			ITUZ:            valid(8),
			ITURegion:       valid(2),
			DistanceKm:      valid(151.3),
			State:           "MA",
			Cnty:            "MA,Suffolk",
			Comment:         "nice signal",
			Fields:          map[string]string{"CONTEST_ID": "CQ-WW-SSB", "SOTA_REF": "W1/HA-001"},
			Confirmations: []Confirmation{
				{Service: ServiceEQSL, Sent: "N", Rcvd: "R"},
				{
					Service: ServiceLoTW, Sent: "Y", SentDate: valid(ts("2026-10-28T15:42:17Z")),
					Rcvd: "Y", RcvdDate: valid(ts("2026-10-30T14:42:17Z")),
				},
			},
			Tags:      []string{"DX", "pota"},
			CreatedAt: ts("2026-10-28T15:00:00Z"),
			UpdatedAt: ts("2026-10-29T09:30:00Z"),
		},
		2: {
			ID:        2,
			UUID:      "6f1c2a9e-1b2c-4d3e-8f40-5a6b7c8d9e02",
			StartUTC:  ts("2026-11-01T03:05:00Z"),
			Call:      "G4XYZ",
			CreatedAt: ts("2026-11-01T03:06:00Z"),
			UpdatedAt: ts("2026-11-01T03:06:00Z"),
		},
		3: {
			ID:              3,
			UUID:            "6f1c2a9e-1b2c-4d3e-8f40-5a6b7c8d9e03",
			StartUTC:        ts("2026-11-15T22:10:00Z"),
			Call:            "JA1ZZZ",
			StationCallsign: "N0CALL",
			FreqHz:          valid[int64](7_030_000),
			Band:            "40m",
			Mode:            "CW",
			RSTSent:         "599",
			RSTRcvd:         "579",
			TxPwr:           valid(5.0),
			Name:            "Taro",
			Gridsquare:      "PM95",
			DXCC:            valid(339),
			Country:         "Japan",
			Cont:            "AS",
			CQZ:             valid(25),
			ITUZ:            valid(45),
			ITURegion:       valid(3),
			Fields:          map[string]string{"SIG": "POTA"},
			Confirmations:   []Confirmation{{Service: ServiceCard, Sent: "Q"}},
			Tags:            []string{"DX"},
			CreatedAt:       ts("2026-11-15T22:12:00Z"),
			UpdatedAt:       ts("2026-11-15T22:12:00Z"),
		},
	}
}

// loadFixture creates a database file at path from the SQL fixture at
// fixture and returns its user_version.
func loadFixture(t *testing.T, fixture, path string) int {
	t.Helper()
	body, err := os.ReadFile(fixture)
	require.NoError(t, err)
	db, err := sql.Open("sqlite", "file:"+path+"?_pragma=foreign_keys(1)")
	require.NoError(t, err)
	_, err = db.ExecContext(t.Context(), string(body))
	require.NoError(t, err)
	version := userVersion(t, db)
	require.NoError(t, db.Close())
	return version
}

// TestUpgradeFromReleasedSchemas opens a database in each released schema
// and checks that it migrates to the latest version with its data intact.
func TestUpgradeFromReleasedSchemas(t *testing.T) {
	fixtures, err := filepath.Glob("testdata/schema-*.sql")
	require.NoError(t, err)
	require.NotEmpty(t, fixtures, "there must be at least one released schema fixture")
	latest := len(mustLoadMigrations(t))

	for _, fixture := range fixtures {
		t.Run(filepath.Base(fixture), func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "logbook.db")
			from := loadFixture(t, fixture, path)
			require.Positive(t, from)
			require.LessOrEqual(t, from, latest)
			var backups []Backup

			s, err := Open(t.Context(), path, Options{
				OnBackup: func(b Backup) { backups = append(backups, b) },
				now:      func() time.Time { return backupTestTime },
			})
			require.NoError(t, err)
			t.Cleanup(func() { assert.NoError(t, s.Close()) })

			assert.Equal(t, latest, userVersion(t, s.DB()))
			if from < latest {
				require.Len(t, backups, 1)
				assert.Equal(t, backupPath(path, from, backupTestTime), backups[0].Path)
				assert.NoError(t, backups[0].PruneErr)
				assert.FileExists(t, backups[0].Path)
			} else {
				assert.Empty(t, backups, "a database at the latest version is not backed up")
			}
			for id, want := range fixtureQSOs(t) {
				got, err := s.Get(t.Context(), id)
				require.NoError(t, err, "qso %d", id)
				assert.Equal(t, want, got, "qso %d", id)
			}
			for table, least := range map[string]int{
				"qso": 3, "lotw_user": 2, "lotw_sync": 1, "lotw_qso_sync": 1,
				"eqsl_ag": 2, "eqsl_sync": 1, "dxcc_cty": 1,
			} {
				var n int
				// table is one of the constants above, never input.
				require.NoError(t, s.DB().QueryRowContext(t.Context(), "SELECT count(*) FROM "+table).Scan(&n))
				assert.GreaterOrEqual(t, n, least, "rows in %s", table)
			}
		})
	}
}
