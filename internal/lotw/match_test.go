package lotw

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/jstewart/jstlogger/internal/logbook"
)

func TestMatch(t *testing.T) {
	start := utc(2025, 3, 1, 12, 0, 0)
	rec := ReportRecord{StationCallsign: "W1AW", Call: "K1ABC", Band: "20M", Mode: "FT8", Start: start}
	q := func(mut func(*logbook.QSO)) logbook.QSO {
		qso := logbook.QSO{StationCallsign: "W1AW", Call: "K1ABC", Band: "20m", Mode: "FT8", StartUTC: start}
		if mut != nil {
			mut(&qso)
		}
		return qso
	}
	at := func(d time.Duration) func(*logbook.QSO) { return func(x *logbook.QSO) { x.StartUTC = start.Add(d) } }

	tests := []struct {
		name string
		rec  ReportRecord
		qsos []logbook.QSO
		want int // -1 = no match
	}{
		{"exact", rec, []logbook.QSO{q(nil)}, 0},
		{"call case", rec, []logbook.QSO{q(func(x *logbook.QSO) { x.Call = "k1abc"; x.StationCallsign = "w1aw" })}, 0},
		{"other call", rec, []logbook.QSO{q(func(x *logbook.QSO) { x.Call = "K1ABD" })}, -1},
		{"other station call", rec, []logbook.QSO{q(func(x *logbook.QSO) { x.StationCallsign = "W1AW/4" })}, -1},
		{"other band", rec, []logbook.QSO{q(func(x *logbook.QSO) { x.Band = "40m" })}, -1},
		{"same mode group", rec, []logbook.QSO{q(func(x *logbook.QSO) { x.Mode = "MFSK"; x.Submode = "FT4" })}, 0},
		{"rtty matches data", rec, []logbook.QSO{q(func(x *logbook.QSO) { x.Mode = "RTTY" })}, 0},
		{"other mode group", rec, []logbook.QSO{q(func(x *logbook.QSO) { x.Mode = "CW" })}, -1},
		{"phone record", ReportRecord{StationCallsign: "W1AW", Call: "K1ABC", Band: "20M", Mode: "SSB", Start: start},
			[]logbook.QSO{q(func(x *logbook.QSO) { x.Mode = "SSB"; x.Submode = "USB" })}, 0},
		{"record submode", ReportRecord{StationCallsign: "W1AW", Call: "K1ABC", Band: "20M", Mode: "MFSK", Submode: "FT4", Start: start},
			[]logbook.QSO{q(nil)}, 0},
		{"15 min after", rec, []logbook.QSO{q(at(15 * time.Minute))}, 0},
		{"15 min before", rec, []logbook.QSO{q(at(-15 * time.Minute))}, 0},
		{"beyond window", rec, []logbook.QSO{q(at(15*time.Minute + time.Second))}, -1},
		{"closest wins", rec, []logbook.QSO{q(at(10 * time.Minute)), q(at(-2 * time.Minute)), q(at(5 * time.Minute))}, 1},
		{"tie keeps first", rec, []logbook.QSO{q(at(3 * time.Minute)), q(at(-3 * time.Minute))}, 0},
		{"skips non-matching", rec, []logbook.QSO{q(func(x *logbook.QSO) { x.Band = "40m" }), q(at(time.Minute))}, 1},
		{"empty", rec, nil, -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			i, ok := Match(tt.rec, tt.qsos)
			if tt.want < 0 {
				assert.False(t, ok)
				return
			}
			assert.True(t, ok)
			assert.Equal(t, tt.want, i)
		})
	}
}
