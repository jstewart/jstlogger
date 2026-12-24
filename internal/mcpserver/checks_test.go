package mcpserver

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/dxcc"
	"github.com/jstewart/jstlogger/internal/eqsl"
	"github.com/jstewart/jstlogger/internal/logbook"
	"github.com/jstewart/jstlogger/internal/lotw"
)

// problemQSOs are seedQSOs, which look right but for W1AW/4's missing
// state, and then QSOs with known problems, oldest first.
func problemQSOs() []logbook.QSO {
	return append(seedQSOs(),
		// 4: on 20m by its frequency.
		logbook.QSO{StartUTC: t0.Add(3 * time.Hour), Call: "K1ABC", StationCallsign: "N0CALL", Band: "40m", Mode: "SSB",
			FreqHz: valid(int64(14_250_000)), DXCC: valid(291), Cont: "NA", State: "MA", CQZ: valid(5)},
		// 5: K1ABC again, two minutes later, from an import.
		logbook.QSO{StartUTC: t0.Add(3*time.Hour + 2*time.Minute), Call: "K1ABC", StationCallsign: "N0CALL", Band: "40m", Mode: "SSB",
			DXCC: valid(291), Cont: "NA", CQZ: valid(5), Tags: []string{"import"}},
		// 6: through a satellite, which WAS doesn't count.
		logbook.QSO{StartUTC: t0.Add(4 * time.Hour), Call: "W5SAT", StationCallsign: "N0CALL", Band: "70cm", Mode: "FM",
			DXCC: valid(291), Cont: "NA", State: "TX", CQZ: valid(4), Fields: map[string]string{"PROP_MODE": "SAT"}},
	)
}

type checked struct {
	Total     int  `json:"total"`
	Truncated bool `json:"truncated"`
	Problems  []struct {
		ID          int64  `json:"id"`
		Start       string `json:"start"`
		Call        string `json:"call"`
		Band        string `json:"band"`
		Problem     string `json:"problem"`
		Detail      string `json:"detail"`
		DuplicateOf int64  `json:"duplicate_of"`
	} `json:"problems"`
}

func TestCheckQSOs(t *testing.T) {
	f := newFixture(t, problemQSOs()...)

	got := callOK[checked](t, f, "check_qsos", args{})
	assert.Equal(t, 2, got.Total)
	assert.False(t, got.Truncated)
	require.Len(t, got.Problems, 2, "newest first")
	dup, band := got.Problems[0], got.Problems[1]
	assert.Equal(t, int64(5), dup.ID)
	assert.Equal(t, "K1ABC", dup.Call)
	assert.Equal(t, "40m", dup.Band)
	assert.Equal(t, t0.Add(3*time.Hour+2*time.Minute).Format(time.RFC3339), dup.Start)
	assert.Equal(t, "likely_duplicate", dup.Problem)
	assert.Equal(t, int64(4), dup.DuplicateOf)
	assert.Contains(t, dup.Detail, "QSO 4, 2 minutes earlier")
	assert.Equal(t, int64(4), band.ID)
	assert.Equal(t, "band_mismatch", band.Problem)
	assert.Equal(t, "the band is 40m, but 14.250 MHz is on 20m", band.Detail)
	assert.Zero(t, band.DuplicateOf)

	got = callOK[checked](t, f, "check_qsos", args{"pattern": "~y import"})
	require.Len(t, got.Problems, 1, "only the import is checked, against the whole log")
	assert.Equal(t, int64(5), got.Problems[0].ID)

	got = callOK[checked](t, f, "check_qsos", args{"limit": 1})
	assert.Equal(t, 2, got.Total)
	assert.True(t, got.Truncated)
	assert.Len(t, got.Problems, 1)

	got = callOK[checked](t, newFixture(t, seedQSOs()...), "check_qsos", nil)
	assert.Zero(t, got.Total)
	assert.NotNil(t, got.Problems, "an empty list, not null")

	assert.Contains(t, callErr(t, f, "check_qsos", args{"pattern": "~Q bogus"}), "invalid pattern")
	assert.Contains(t, callErr(t, f, "check_qsos", args{"limit": -1}), "negative")
}

type skippedOut struct {
	Skipped struct {
		NoState    int `json:"no_state"`
		Ineligible int `json:"ineligible"`
	} `json:"skipped"`
	SkippedQSOs []struct {
		ID     int64  `json:"id"`
		Start  string `json:"start"`
		Call   string `json:"call"`
		Band   string `json:"band"`
		Reason string `json:"reason"`
	} `json:"skipped_qsos"`
	SkippedTruncated bool `json:"skipped_truncated"`
}

func TestAwardProgressSkippedQSOs(t *testing.T) {
	f := newFixture(t, problemQSOs()...)

	got := callOK[skippedOut](t, f, "award_progress", args{"award": "WAS"})
	assert.Equal(t, 2, got.Skipped.NoState)
	assert.Equal(t, 1, got.Skipped.Ineligible)
	require.Len(t, got.SkippedQSOs, 3, "the QSOs behind the counts, newest first")
	sat, k1abc, w1aw := got.SkippedQSOs[0], got.SkippedQSOs[1], got.SkippedQSOs[2]
	assert.Equal(t, int64(6), sat.ID)
	assert.Equal(t, "W5SAT", sat.Call)
	assert.Equal(t, "70cm", sat.Band)
	assert.Equal(t, "band, satellite or repeater doesn't count", sat.Reason)
	assert.Equal(t, int64(5), k1abc.ID)
	assert.Equal(t, "no US state", k1abc.Reason)
	assert.Equal(t, int64(3), w1aw.ID)
	assert.Equal(t, t0.Add(2*time.Hour).Format(time.RFC3339), w1aw.Start)
	assert.False(t, got.SkippedTruncated)

	got = callOK[skippedOut](t, f, "award_progress", args{"award": "WAS", "limit": 2})
	assert.Len(t, got.SkippedQSOs, 2)
	assert.True(t, got.SkippedTruncated)

	got = callOK[skippedOut](t, f, "award_progress", args{"award": "WAS", "station_callsigns": []string{"N0CALL/M"}})
	require.Len(t, got.SkippedQSOs, 1, "only the stations asked about")
	assert.Equal(t, int64(3), got.SkippedQSOs[0].ID)

	got = callOK[skippedOut](t, newFixture(t), "award_progress", args{"award": "WAS"})
	assert.NotNil(t, got.SkippedQSOs, "an empty list, not null")
}

// failingSlotIDs is a logbook whose AwardSlotIDs fails.
type failingSlotIDs struct{ *logbook.SQLiteStore }

func (failingSlotIDs) AwardSlotIDs(context.Context, logbook.Expr, []logbook.AwardSlot, int) ([]int64, error) {
	return nil, errBoom
}

// failingIndex is a logbook whose Index fails.
type failingIndex struct{ *logbook.SQLiteStore }

func (failingIndex) Index(context.Context, logbook.Expr, logbook.Sort, int, int) ([]logbook.QSO, error) {
	return nil, errBoom
}

func TestAwardProgressSkippedQSOsFail(t *testing.T) {
	f := newFixture(t, problemQSOs()...)
	for name, lb := range map[string]Logbook{"slot ids": failingSlotIDs{f.log}, "index": failingIndex{f.log}} {
		t.Run(name, func(t *testing.T) {
			c := connect(t, Config{Logbook: lb, DXCC: dxcc.Default(), LoTW: lotw.NewStore(f.log.DB()), EQSL: eqsl.NewStore(f.log.DB())})
			text, isErr := call(t, c, "award_progress", args{"award": "WAS"})
			assert.True(t, isErr)
			assert.Contains(t, text, "boom")
		})
	}
}
