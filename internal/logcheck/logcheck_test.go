package logcheck

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/logbook"
)

var t0 = time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)

// at returns t0 plus m minutes.
func at(m int) time.Time { return t0.Add(time.Duration(m) * time.Minute) }

// mhz returns f MHz in Hz, as logbook.QSO holds frequencies.
func mhz(f float64) sql.Null[int64] { return sql.Null[int64]{V: int64(f * 1e6), Valid: true} }

// fakeLog is a Source holding every QSO in all, and the ones a pattern
// matches in scoped.
type fakeLog struct {
	all, scoped []logbook.QSO
	err         error
}

func (f fakeLog) Briefs(_ context.Context, e logbook.Expr) ([]logbook.QSO, error) {
	if e == nil {
		return f.all, f.err
	}
	return f.scoped, f.err
}

func TestDuplicate(t *testing.T) {
	q := logbook.QSO{ID: 1, StartUTC: at(0), Call: "W1AW", Band: "20m", Mode: "MFSK", Submode: "FT8"}
	with := func(change func(*logbook.QSO)) logbook.QSO {
		c := q
		change(&c)
		return c
	}
	tests := []struct {
		name string
		b    logbook.QSO
		want bool
	}{
		{"same", with(func(c *logbook.QSO) { c.ID = 2 }), true},
		{"case and minutes apart", with(func(c *logbook.QSO) { c.Call, c.Mode, c.StartUTC = "w1aw", "mfsk", at(15) }), true},
		{"earlier", with(func(c *logbook.QSO) { c.StartUTC = at(-15) }), true},
		{"too far apart", with(func(c *logbook.QSO) { c.StartUTC = at(16) }), false},
		{"other band", with(func(c *logbook.QSO) { c.Band = "40m" }), false},
		{"other submode", with(func(c *logbook.QSO) { c.Submode = "FT4" }), false},
		{"other call", with(func(c *logbook.QSO) { c.Call = "W1AW/P" }), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, Duplicate(q, tt.b))
			assert.Equal(t, tt.want, Duplicate(tt.b, q), "either way round")
		})
	}
}

func TestCheck(t *testing.T) {
	log := []logbook.QSO{
		{ID: 1, StartUTC: at(0), Call: "W1AW", Band: "20m", Mode: "CW", FreqHz: mhz(14.030)},
		{ID: 2, StartUTC: at(3), Call: "W1AW", Band: "20m", Mode: "CW", FreqHz: mhz(14.031)},
		{ID: 3, StartUTC: at(10), Call: "K1ABC", Band: "40m", Mode: "SSB", FreqHz: mhz(14.250)},
		{ID: 4, StartUTC: at(20), Call: "G4ABC", Mode: "MFSK", Submode: "FT8", FreqHz: mhz(14.074)},
		{ID: 5, StartUTC: at(30), Call: "JA1XYZ", Band: "20m", Mode: "CW", FreqHz: mhz(14.400)},
		{ID: 6, StartUTC: at(40), Call: "VE3ABC", Band: "20m", Mode: "SSB"},
		{ID: 7, StartUTC: at(50), Call: "DL1ABC", Band: "20m", Mode: "MFSK", Submode: "FT8", FreqHz: mhz(14.074)},
	}

	got, err := Check(t.Context(), fakeLog{all: log}, nil)
	require.NoError(t, err)
	want := []Problem{
		{QSO: log[4], Kind: OutOfBand, Detail: "14.400 MHz isn't in any amateur band"},
		{QSO: log[3], Kind: BandMismatch, Detail: "no band is logged; 14.074 MHz is on 20m"},
		{QSO: log[2], Kind: BandMismatch, Detail: "the band is 40m, but 14.250 MHz is on 20m"},
		{QSO: log[1], Kind: LikelyDuplicate, Of: 1, Detail: "same call, band and mode as QSO 1, 3 minutes earlier"},
	}
	assert.Equal(t, want, got, "newest first, without the QSOs that look right")
}

func TestCheckScoped(t *testing.T) {
	old := logbook.QSO{ID: 1, StartUTC: at(0), Call: "W1AW", Band: "20m", Mode: "CW"}
	imported := logbook.QSO{ID: 9, StartUTC: at(2), Call: "W1AW", Band: "20m", Mode: "CW"}
	outside := logbook.QSO{ID: 2, StartUTC: at(4), Call: "W1AW", Band: "20m", Mode: "CW", FreqHz: mhz(7.030)}

	got, err := Check(t.Context(), fakeLog{all: []logbook.QSO{old, imported, outside}, scoped: []logbook.QSO{imported}}, logbook.All{})
	require.NoError(t, err)
	assert.Equal(t, []Problem{
		{QSO: imported, Kind: LikelyDuplicate, Of: 1, Detail: "same call, band and mode as QSO 1, 2 minutes earlier"},
	}, got, "a QSO in scope is checked against the whole log, reported once, and problems outside it aren't reported")

	later := logbook.QSO{ID: 3, StartUTC: at(10), Call: "W1AW", Band: "20m", Mode: "CW"}
	got, err = Check(t.Context(), fakeLog{all: []logbook.QSO{imported, later}, scoped: []logbook.QSO{imported}}, logbook.All{})
	require.NoError(t, err)
	assert.Equal(t, []Problem{
		{QSO: imported, Kind: LikelyDuplicate, Of: 3, Detail: "same call, band and mode as QSO 3, 8 minutes later"},
	}, got, "a QSO in scope can be the earlier of the two")
}

func TestCheckSameMinute(t *testing.T) {
	a := logbook.QSO{ID: 1, StartUTC: at(0), Call: "W1AW", Band: "20m", Mode: "CW"}
	b := logbook.QSO{ID: 2, StartUTC: at(0).Add(20 * time.Second), Call: "W1AW", Band: "20m", Mode: "CW"}
	c := logbook.QSO{ID: 3, StartUTC: at(1), Call: "W1AW", Band: "20m", Mode: "CW"}
	got, err := Check(t.Context(), fakeLog{all: []logbook.QSO{a, b, c}}, nil)
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "same call, band and mode as QSO 2, 1 minute earlier", got[0].Detail)
	assert.Equal(t, "same call, band and mode as QSO 1, within the same minute", got[1].Detail)
}

func TestCheckFails(t *testing.T) {
	boom := errors.New("boom")
	_, err := Check(t.Context(), fakeLog{err: boom}, nil)
	assert.ErrorIs(t, err, boom)
}

func TestKindString(t *testing.T) {
	for k, want := range map[Kind]string{
		BandMismatch: "band_mismatch", OutOfBand: "out_of_band", LikelyDuplicate: "likely_duplicate",
	} {
		assert.Equal(t, want, k.String())
	}
}
