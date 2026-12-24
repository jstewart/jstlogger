package awards

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/logbook"
)

// fakeAwardSlots is an AwardSlotter that returns slots, recording the
// expression it was asked for.
type fakeAwardSlots struct {
	slots []logbook.AwardSlot
	err   error
	got   logbook.Expr
}

func (f *fakeAwardSlots) AwardSlots(_ context.Context, e logbook.Expr) ([]logbook.AwardSlot, error) {
	f.got = e
	return f.slots, f.err
}

// progress returns the progress toward a that slots make.
func progress(t *testing.T, a Award, slots ...logbook.AwardSlot) Progress {
	t.Helper()
	p, err := CheckProgress(t.Context(), &fakeAwardSlots{slots: slots}, a, nil)
	require.NoError(t, err)
	return p
}

// tally returns p's tally for band and class, failing when it has none.
func tally(t *testing.T, p Progress, band string, class Class) Tally {
	t.Helper()
	got, ok := p.Tally(band, class)
	require.True(t, ok, "tally for band %q, class %v", band, class)
	return got
}

// keys returns the keys of items.
func keys(items []Item) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, it.Key)
	}
	return out
}

func TestProgressEmptyLog(t *testing.T) {
	tests := []struct {
		award       Award
		goal, total int
	}{
		{DXCC, 100, 340},
		{WAS, 50, 50},
		{WAZ, 40, 40},
		{WAC, 6, 6},
	}
	for _, tt := range tests {
		t.Run(tt.award.String(), func(t *testing.T) {
			p := progress(t, tt.award)
			assert.Equal(t, tt.award, p.Award)
			assert.Equal(t, tt.goal, p.Goal)
			assert.Zero(t, p.Skipped)
			require.Len(t, p.Tallies, 4, "every class over all bands, and no band")
			for i, class := range []Class{Mixed, Phone, CW, Digital} {
				got := p.Tallies[i]
				assert.Empty(t, got.Band)
				assert.Equal(t, class, got.Class)
				assert.Zero(t, got.Worked)
				assert.Zero(t, got.Confirmed)
				assert.Len(t, got.Missing, tt.total)
				assert.Empty(t, got.Unconfirmed)
			}
		})
	}
}

func TestProgressDXCC(t *testing.T) {
	lotw, card, eqsl := []string{"lotw"}, []string{"card"}, []string{"eqsl"}
	p := progress(t, DXCC,
		logbook.AwardSlot{DXCC: 291, Band: "20m", Mode: "SSB", ConfirmedBy: lotw, QSOs: 3},
		logbook.AwardSlot{DXCC: 291, Band: "40m", Mode: "CW", QSOs: 1},
		logbook.AwardSlot{DXCC: 223, Band: "20m", Mode: "CW", ConfirmedBy: card, QSOs: 1},
		logbook.AwardSlot{DXCC: 230, Band: "20m", Mode: "MFSK", Submode: "FT8", ConfirmedBy: eqsl, QSOs: 1},
		logbook.AwardSlot{DXCC: 1, Band: "20m", Mode: "CW", ConfirmedBy: []string{"clublog"}, QSOs: 1},
		// Unknown mode and band still count for the mixed award.
		logbook.AwardSlot{DXCC: 339, ConfirmedBy: lotw, QSOs: 1},
	)

	all := tally(t, p, "", Mixed)
	assert.Equal(t, 5, all.Worked)
	assert.Equal(t, 3, all.Confirmed)
	assert.Len(t, all.Missing, 335)
	assert.Equal(t, []Item{
		{Key: "1", Name: "CANADA"},
		{Key: "230", Name: "FEDERAL REPUBLIC OF GERMANY"},
	}, all.Unconfirmed, "eQSL and Club Log don't count for DXCC")

	phone := tally(t, p, "", Phone)
	assert.Equal(t, 1, phone.Worked)
	assert.Equal(t, 1, phone.Confirmed)

	cw := tally(t, p, "", CW)
	assert.Equal(t, 3, cw.Worked)
	assert.Equal(t, 1, cw.Confirmed)
	assert.Equal(t, []string{"1", "291"}, keys(cw.Unconfirmed), "confirmed on phone, but not on CW")

	assert.Equal(t, 1, tally(t, p, "", Digital).Worked)
	assert.Equal(t, 4, tally(t, p, "20m", Mixed).Worked)
	assert.Equal(t, []string{"291"}, keys(tally(t, p, "40m", Mixed).Unconfirmed))
	assert.Equal(t, 2, tally(t, p, "20m", CW).Worked)

	_, ok := p.Tally("15m", Mixed)
	assert.False(t, ok, "a band with no QSOs")
	_, ok = p.Tally(" 20M ", Mixed)
	assert.True(t, ok, "the band ignores case and space")
}

func TestProgressBandOrder(t *testing.T) {
	p := progress(t, DXCC,
		logbook.AwardSlot{DXCC: 291, Band: "20m", Mode: "CW", QSOs: 1},
		logbook.AwardSlot{DXCC: 291, Band: "6m", Mode: "CW", QSOs: 1},
		logbook.AwardSlot{DXCC: 291, Band: "160m", Mode: "CW", QSOs: 1},
	)
	var bands []string
	for _, ty := range p.Tallies {
		if ty.Class == Mixed {
			bands = append(bands, ty.Band)
		}
	}
	assert.Equal(t, []string{"", "160m", "20m", "6m"}, bands)
	assert.Len(t, p.Tallies, 16)
}

func TestProgressDXCCDeleted(t *testing.T) {
	p := progress(t, DXCC,
		logbook.AwardSlot{DXCC: 291, Band: "20m", Mode: "CW", ConfirmedBy: []string{"lotw"}, QSOs: 1},
		logbook.AwardSlot{DXCC: 229, Band: "20m", Mode: "CW", ConfirmedBy: []string{"card"}, QSOs: 1},
		logbook.AwardSlot{DXCC: 81, Band: "20m", Mode: "CW", QSOs: 1},
	)
	got := tally(t, p, "", Mixed)
	assert.Equal(t, 1, got.Worked, "current entities only")
	assert.Equal(t, 1, got.Confirmed)
	assert.Empty(t, got.Unconfirmed)
	assert.Equal(t, 2, got.DeletedWorked)
	assert.Equal(t, 1, got.DeletedConfirmed)
	assert.NotContains(t, keys(got.Missing), "2", "a deleted entity can't be worked any more")
}

func TestProgressWAS(t *testing.T) {
	lotw := []string{"lotw"}
	slot := func(dxcc int, state string, by []string) logbook.AwardSlot {
		return logbook.AwardSlot{DXCC: dxcc, State: state, Band: "20m", Mode: "CW", ConfirmedBy: by, QSOs: 1}
	}
	p := progress(t, WAS,
		slot(291, "CT", lotw),
		slot(291, "MA", []string{"eqsl"}),
		slot(291, "DC", lotw),
		slot(6, "", lotw),
		slot(110, "HI", nil),
		// Other countries' provinces are not US states: the Italian province
		// of Alessandria, and Mato Grosso in Brazil.
		slot(248, "AL", lotw),
		slot(108, "MT", lotw),
		// Puerto Rico is its own entity and no state.
		slot(202, "PR", lotw),
	)
	got := tally(t, p, "", Mixed)
	assert.Equal(t, 5, got.Worked)
	assert.Equal(t, 3, got.Confirmed)
	assert.Equal(t, []Item{{Key: "HI", Name: "Hawaii"}, {Key: "MA", Name: "Massachusetts"}}, got.Unconfirmed)
	assert.Len(t, got.Missing, 45)
	assert.NotContains(t, keys(got.Missing), "MD", "DC counts as Maryland")
	assert.NotContains(t, keys(got.Missing), "AK", "the Alaska entity is the state, even without one logged")
	assert.Contains(t, keys(got.Missing), "AL")
	assert.Zero(t, p.Skipped)
}

func TestProgressWAZ(t *testing.T) {
	slot := func(zone int, by ...string) logbook.AwardSlot {
		return logbook.AwardSlot{DXCC: 291, CQZ: zone, Band: "20m", Mode: "CW", ConfirmedBy: by, QSOs: 1}
	}
	p := progress(t, WAZ, slot(5, "lotw"), slot(4, "card"), slot(3, "eqsl"), slot(40, "clublog"), slot(14))
	got := tally(t, p, "", Mixed)
	assert.Equal(t, 5, got.Worked)
	assert.Equal(t, 3, got.Confirmed, "CQ accepts eQSL")
	assert.Equal(t, []Item{{Key: "14", Name: "Zone 14"}, {Key: "40", Name: "Zone 40"}}, got.Unconfirmed)
	assert.Equal(t, []string{"1", "2", "6"}, keys(got.Missing)[:3], "in number order")
}

func TestProgressSkipped(t *testing.T) {
	slots := []logbook.AwardSlot{
		{DXCC: 0, Band: "20m", Mode: "SSB", QSOs: 2},
		{DXCC: 999, CQZ: 41, Band: "20m", Mode: "SSB", QSOs: 1},
		{DXCC: 291, Band: "20m", Mode: "SSB", QSOs: 4},
		{DXCC: 291, State: "ZZ", CQZ: 5, Band: "20m", Mode: "SSB", QSOs: 8},
		{DXCC: 291, State: "CT", CQZ: 5, Band: "60m", Mode: "SSB", QSOs: 16},
		{DXCC: 291, State: "CT", CQZ: 5, Band: "70cm", Mode: "FM", PropMode: "SAT", QSOs: 32},
		{DXCC: 291, State: "CT", CQZ: 5, Band: "2m", Mode: "FM", PropMode: "RPT", QSOs: 64},
	}
	tests := []struct {
		award  Award
		want   Skipped
		worked int
	}{
		{DXCC, Skipped{NoEntity: 3, Ineligible: 112}, 1},
		{WAS, Skipped{NoEntity: 3, NoState: 12, Ineligible: 112}, 0},
		// CQ has no rule against 60m.
		{WAZ, Skipped{NoZone: 7, Ineligible: 96}, 1},
	}
	for _, tt := range tests {
		t.Run(tt.award.String(), func(t *testing.T) {
			p := progress(t, tt.award, slots...)
			assert.Equal(t, tt.want, p.Skipped)
			assert.Equal(t, tt.want, sumSkipped(p.SkippedSlots), "the skipped slots make up the counts")
			assert.Equal(t, tt.worked, tally(t, p, "", Mixed).Worked)
		})
	}
}

// sumSkipped adds up the QSOs in slots by why they were skipped.
func sumSkipped(slots []SkippedSlot) Skipped {
	var s Skipped
	for _, sl := range slots {
		switch sl.Reason {
		case NoEntity:
			s.NoEntity += sl.Slot.QSOs
		case NoState:
			s.NoState += sl.Slot.QSOs
		case NoZone:
			s.NoZone += sl.Slot.QSOs
		case NoContinent:
			s.NoContinent += sl.Slot.QSOs
		case Ineligible:
			s.Ineligible += sl.Slot.QSOs
		}
	}
	return s
}

func TestProgressSkippedSlots(t *testing.T) {
	noState := logbook.AwardSlot{DXCC: 291, CQZ: 5, Band: "20m", Mode: "SSB", QSOs: 4}
	sat := logbook.AwardSlot{DXCC: 291, State: "CT", CQZ: 5, Band: "70cm", Mode: "FM", PropMode: "SAT", QSOs: 2}
	japan := logbook.AwardSlot{DXCC: 339, CQZ: 25, Band: "20m", Mode: "SSB", QSOs: 8}
	p := progress(t, WAS, noState, sat, japan,
		logbook.AwardSlot{DXCC: 291, State: "CT", CQZ: 5, Band: "20m", Mode: "SSB", QSOs: 1})

	assert.Equal(t, []SkippedSlot{{Slot: noState, Reason: NoState}, {Slot: sat, Reason: Ineligible}}, p.SkippedSlots,
		"in the order given, without QSOs that could never count, such as Japan for WAS")
}

func TestReasonString(t *testing.T) {
	for r, want := range map[Reason]string{
		NoEntity: "no DXCC entity", NoState: "no US state", NoZone: "no CQ zone",
		NoContinent: "no continent", Ineligible: "band, satellite or repeater doesn't count",
	} {
		assert.Equal(t, want, r.String())
	}
}

func TestProgressRelayed(t *testing.T) {
	tests := []struct {
		propMode string
		counts   bool
	}{
		{"", true},
		{"F2", true},
		{"EME", true},
		{"SAT", false},
		{"RPT", false},
		{"ECH", false},
		{"IRL", false},
		{"INTERNET", false},
	}
	for _, a := range []Award{DXCC, WAS, WAZ} {
		for _, tt := range tests {
			t.Run(a.String()+"/"+tt.propMode, func(t *testing.T) {
				p := progress(t, a, logbook.AwardSlot{DXCC: 291, State: "CT", CQZ: 5, Band: "2m", PropMode: tt.propMode, QSOs: 1})
				worked, skipped := 1, 0
				if !tt.counts {
					worked, skipped = 0, 1
				}
				assert.Equal(t, worked, tally(t, p, "", Mixed).Worked)
				assert.Equal(t, Skipped{Ineligible: skipped}, p.Skipped)
			})
		}
	}
}

func TestProgressConfirmedBy(t *testing.T) {
	tests := []struct {
		service   string
		dxcc, was int
		waz       int
	}{
		{logbook.ServiceLoTW, 1, 1, 1},
		{logbook.ServiceCard, 1, 1, 1},
		{logbook.ServiceEQSL, 0, 0, 1},
		{logbook.ServiceClubLog, 0, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.service, func(t *testing.T) {
			slot := logbook.AwardSlot{DXCC: 291, State: "CT", CQZ: 5, Band: "20m", ConfirmedBy: []string{tt.service}, QSOs: 1}
			assert.Equal(t, tt.dxcc, tally(t, progress(t, DXCC, slot), "", Mixed).Confirmed, "DXCC")
			assert.Equal(t, tt.was, tally(t, progress(t, WAS, slot), "", Mixed).Confirmed, "WAS")
			assert.Equal(t, tt.waz, tally(t, progress(t, WAZ, slot), "", Mixed).Confirmed, "WAZ")
		})
	}
}

func TestProgressStations(t *testing.T) {
	f := &fakeAwardSlots{}
	_, err := CheckProgress(t.Context(), f, DXCC, nil)
	require.NoError(t, err)
	assert.Equal(t, logbook.Filter{}, f.got, "every station")

	_, err = CheckProgress(t.Context(), f, DXCC, []string{"W1AW"})
	require.NoError(t, err)
	assert.Equal(t, logbook.Filter{StationCallsigns: []string{"W1AW"}}, f.got)
}

func TestProgressErrors(t *testing.T) {
	f := &fakeAwardSlots{err: errors.New("boom")}
	_, err := CheckProgress(t.Context(), f, WAS, nil)
	require.ErrorIs(t, err, f.err)
	assert.ErrorContains(t, err, "WAS")

	_, err = CheckProgress(t.Context(), &fakeAwardSlots{}, Award(99), nil)
	require.ErrorIs(t, err, ErrUnknownAward)
}

func TestParseAward(t *testing.T) {
	for _, a := range []Award{DXCC, WAS, WAZ} {
		got, err := ParseAward(" " + a.String() + " ")
		require.NoError(t, err)
		assert.Equal(t, a, got)
	}
	got, err := ParseAward("waz")
	require.NoError(t, err)
	assert.Equal(t, WAZ, got)
	assert.Equal(t, "Award(99)", Award(99).String())
	_, err = ParseAward("VUCC")
	require.ErrorIs(t, err, ErrUnknownAward)
}

func TestAwardItems(t *testing.T) {
	assert.Len(t, DXCC.Items(), 340)
	assert.Len(t, WAS.Items(), 50)
	assert.Len(t, WAZ.Items(), 40)
	assert.Equal(t, []Item{
		{Key: "AF", Name: "Africa"}, {Key: "AS", Name: "Asia"}, {Key: "EU", Name: "Europe"},
		{Key: "NA", Name: "North America"}, {Key: "OC", Name: "Oceania"}, {Key: "SA", Name: "South America"},
	}, WAC.Items())
	assert.Empty(t, Award(99).Items())

	WAS.Items()[0].Name = "changed"
	assert.Equal(t, "Alabama", WAS.Items()[0].Name, "callers get a copy")
}

func TestAwardCountsBand(t *testing.T) {
	assert.False(t, DXCC.CountsBand("60m"))
	assert.False(t, WAS.CountsBand(" 60M "))
	assert.True(t, WAZ.CountsBand("60m"))
	assert.False(t, WAC.CountsBand("60m"), "WAC has no 60m endorsement")
	assert.True(t, WAC.CountsBand("20m"))
	assert.True(t, DXCC.CountsBand("20m"))
	assert.False(t, Award(99).CountsBand("20m"))
}

func TestParseClass(t *testing.T) {
	for _, c := range []Class{Mixed, Phone, CW, Digital} {
		got, ok := ParseClass(" " + c.String() + " ")
		assert.True(t, ok)
		assert.Equal(t, c, got)
	}
	got, ok := ParseClass("cw")
	assert.True(t, ok)
	assert.Equal(t, CW, got)
	_, ok = ParseClass("RTTY")
	assert.False(t, ok)
}

func TestProgressWAC(t *testing.T) {
	lotw, card, eqsl := []string{"lotw"}, []string{"card"}, []string{"eqsl"}
	p := progress(t, WAC,
		// The logged continent decides, even where it isn't the entity's.
		logbook.AwardSlot{DXCC: 291, Continent: "NA", Band: "20m", Mode: "SSB", ConfirmedBy: lotw, QSOs: 2},
		logbook.AwardSlot{DXCC: 390, Continent: "EU", Band: "20m", Mode: "CW", ConfirmedBy: card, QSOs: 1},
		// Without one, the entity's continent: Hawaii is in Oceania.
		logbook.AwardSlot{DXCC: 110, Band: "40m", Mode: "CW", ConfirmedBy: lotw, QSOs: 1},
		logbook.AwardSlot{DXCC: 339, Continent: "XX", Band: "40m", Mode: "CW", QSOs: 1},
		// eQSL can't be checked for AG status, so it doesn't count.
		logbook.AwardSlot{DXCC: 100, Continent: "SA", Band: "20m", Mode: "MFSK", Submode: "FT8", ConfirmedBy: eqsl, QSOs: 1},
		// 60m counts for the basic award, but has no endorsement.
		logbook.AwardSlot{DXCC: 1, Continent: "NA", Band: "60m", Mode: "CW", ConfirmedBy: card, QSOs: 1},
		logbook.AwardSlot{Continent: "AF", Band: "60m", Mode: "CW", ConfirmedBy: lotw, QSOs: 1},
	)

	all := tally(t, p, "", Mixed)
	assert.Equal(t, 6, all.Worked)
	assert.Equal(t, 4, all.Confirmed)
	assert.Equal(t, []string{"AS", "SA"}, keys(all.Unconfirmed))
	assert.Empty(t, all.Missing)

	assert.Equal(t, []string{"SA"}, keys(tally(t, p, "", CW).Missing), "60m QSOs count for all bands")
	assert.Equal(t, 3, tally(t, p, "20m", Mixed).Worked)
	assert.Equal(t, []string{"AF", "AS", "EU", "OC", "SA"}, keys(tally(t, p, "20m", Phone).Missing))
	_, ok := p.Tally("60m", Mixed)
	assert.False(t, ok, "no 60m tally")
	assert.Zero(t, p.Skipped)
}

func TestProgressWACSkipped(t *testing.T) {
	p := progress(t, WAC,
		// Antarctica doesn't count, whatever the log or country file says.
		logbook.AwardSlot{DXCC: 13, Continent: "AN", Band: "20m", QSOs: 1},
		logbook.AwardSlot{DXCC: 13, Continent: "SA", Band: "20m", QSOs: 2},
		logbook.AwardSlot{Continent: "AN", Band: "20m", QSOs: 4},
		// No continent, logged or known for the entity.
		logbook.AwardSlot{Band: "20m", QSOs: 8},
		logbook.AwardSlot{DXCC: 2, Continent: " ", Band: "20m", QSOs: 16},
		// Satellites and repeaters have their own endorsement or don't count.
		logbook.AwardSlot{Continent: "EU", Band: "70cm", PropMode: "SAT", ConfirmedBy: []string{"lotw"}, QSOs: 32},
		logbook.AwardSlot{Continent: "EU", Band: "2m", PropMode: "RPT", QSOs: 64},
	)
	assert.Equal(t, Skipped{NoContinent: 24, Ineligible: 96}, p.Skipped)
	assert.Zero(t, tally(t, p, "", Mixed).Worked)
}
