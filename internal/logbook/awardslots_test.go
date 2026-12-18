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
