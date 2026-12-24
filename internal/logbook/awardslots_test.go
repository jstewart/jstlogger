package logbook

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestAwardSlots(t *testing.T) {
	s := newTestStore(t)
	rcvd := func(service string) Confirmation { return Confirmation{Service: service, Rcvd: "Y"} }
	at := func(i int) time.Time { return queryT0.Add(time.Duration(i) * time.Minute) }
	seed(t, s,
		// QSOs with Connecticut on 20m FT8: two unconfirmed, one confirmed.
		QSO{StartUTC: at(0), Call: "W1AW", Band: "20m", Mode: "MFSK", Submode: "FT8", DXCC: valid(291), State: "CT", CQZ: valid(5), Cont: "NA"},
		QSO{StartUTC: at(1), Call: "K1ABC", Band: "20m", Mode: "MFSK", Submode: "FT8", DXCC: valid(291), State: " ct", CQZ: valid(5), Cont: " na"},
		QSO{StartUTC: at(2), Call: "W1AW", Band: "20m", Mode: "MFSK", Submode: "FT8", DXCC: valid(291), State: "CT", CQZ: valid(5), Cont: "NA",
			Confirmations: []Confirmation{rcvd(ServiceLoTW)}},
		// Another state, through a satellite.
		QSO{StartUTC: at(3), Call: "W1ABC", Band: "70cm", Mode: "FM", DXCC: valid(291), State: "MA", CQZ: valid(5),
			Fields: map[string]string{"PROP_MODE": "sat"}},
		QSO{StartUTC: at(4), Call: "G4ABC", Band: "40m", Mode: "CW", DXCC: valid(223), CQZ: valid(14),
			Confirmations: []Confirmation{rcvd(ServiceLoTW), rcvd(ServiceCard)}},
		// A requested card is no confirmation; a verified one is.
		QSO{StartUTC: at(5), Call: "G4ABC", Band: "40m", Mode: "CW", DXCC: valid(223), CQZ: valid(14),
			Confirmations: []Confirmation{rcvd(ServiceEQSL), {Service: ServiceCard, Rcvd: "R"}}},
		QSO{StartUTC: at(6), Call: "G4ABC", Band: "80m", Mode: "CW", DXCC: valid(223), CQZ: valid(14),
			Confirmations: []Confirmation{{Service: ServiceCard, Rcvd: "V"}}},
		// No entity, state or zone.
		QSO{StartUTC: at(7), Call: "W1AW/MM", Band: "20m", Mode: "SSB"},
	)
	england := []AwardSlot{
		{DXCC: 223, CQZ: 14, Band: "40m", Mode: "CW", ConfirmedBy: []string{ServiceCard, ServiceLoTW}, QSOs: 1},
		{DXCC: 223, CQZ: 14, Band: "40m", Mode: "CW", ConfirmedBy: []string{ServiceEQSL}, QSOs: 1},
		{DXCC: 223, CQZ: 14, Band: "80m", Mode: "CW", ConfirmedBy: []string{ServiceCard}, QSOs: 1},
	}

	got, err := s.AwardSlots(t.Context(), nil)
	require.NoError(t, err)
	assert.ElementsMatch(t, append([]AwardSlot{
		{Band: "20m", Mode: "SSB", QSOs: 1},
		{DXCC: 291, State: "CT", CQZ: 5, Continent: "NA", Band: "20m", Mode: "MFSK", Submode: "FT8", QSOs: 2},
		{DXCC: 291, State: "CT", CQZ: 5, Continent: "NA", Band: "20m", Mode: "MFSK", Submode: "FT8", ConfirmedBy: []string{ServiceLoTW}, QSOs: 1},
		{DXCC: 291, State: "MA", CQZ: 5, Band: "70cm", Mode: "FM", PropMode: "SAT", QSOs: 1},
	}, england...), got)

	got, err = s.AwardSlots(t.Context(), Filter{DXCC: []int{223}})
	require.NoError(t, err)
	assert.Equal(t, england, got)

	got, err = s.AwardSlots(t.Context(), Filter{DXCC: []int{1}})
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestAwardSlotsInvalidFilter(t *testing.T) {
	s := newTestStore(t)
	_, err := s.AwardSlots(t.Context(), Filter{Confirmed: Confirmed(99)})
	require.ErrorIs(t, err, ErrInvalidFilter)
}

func TestAwardSlotIDs(t *testing.T) {
	s := newTestStore(t)
	at := func(i int) time.Time { return queryT0.Add(time.Duration(i) * time.Minute) }
	us := func(i int, call, band, mode, submode, state string) QSO {
		return QSO{StartUTC: at(i), Call: call, Band: band, Mode: mode, Submode: submode,
			DXCC: valid(291), State: state, CQZ: valid(5), Cont: "NA", StationCallsign: "N0CALL"}
	}
	confirmed := us(1, "K1ABC", "20m", "MFSK", "FT8", "")
	confirmed.Confirmations = []Confirmation{{Service: ServiceLoTW, Rcvd: "Y"}}
	other := us(4, "W9XYZ", "20m", "MFSK", "FT8", "")
	other.StationCallsign = "N0CALL/P"
	qs := seed(t, s,
		us(0, "W1AW", "20m", "MFSK", "FT8", ""),
		confirmed,
		us(2, "K5OLD", "40m", "CW", "", ""),
		us(3, "W1XX", "20m", "MFSK", "FT8", " ct"),
		other,
	)
	noState20m := AwardSlot{DXCC: 291, CQZ: 5, Continent: "NA", Band: "20m", Mode: "MFSK", Submode: "FT8"}
	noState40m := AwardSlot{DXCC: 291, CQZ: 5, Continent: "NA", Band: "40m", Mode: "CW"}
	ct20m := noState20m
	ct20m.State = "CT"
	mine := Filter{StationCallsigns: []string{"N0CALL"}}

	tests := []struct {
		name  string
		e     Expr
		slots []AwardSlot
		limit int
		want  []int64
	}{
		{"one slot, confirmed or not, newest first", mine, []AwardSlot{noState20m}, 10, []int64{qs[1].ID, qs[0].ID}},
		{"several slots", mine, []AwardSlot{noState20m, noState40m}, 10, []int64{qs[2].ID, qs[1].ID, qs[0].ID}},
		{"up to the limit", mine, []AwardSlot{noState20m, noState40m}, 2, []int64{qs[2].ID, qs[1].ID}},
		{"values as the slots hold them", mine, []AwardSlot{ct20m}, 10, []int64{qs[3].ID}},
		{"every QSO with no expression", nil, []AwardSlot{noState20m}, 10, []int64{qs[4].ID, qs[1].ID, qs[0].ID}},
		{"no slots", mine, nil, 10, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := s.AwardSlotIDs(t.Context(), tt.e, tt.slots, tt.limit)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestAwardSlotIDsInvalidFilter(t *testing.T) {
	s := newTestStore(t)
	_, err := s.AwardSlotIDs(t.Context(), Filter{Confirmed: Confirmed(99)}, []AwardSlot{{}}, 10)
	require.ErrorIs(t, err, ErrInvalidFilter)
}
