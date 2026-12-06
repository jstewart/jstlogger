package logbook

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSlots(t *testing.T) {
	s := newTestStore(t)
	rcvd := func(service string) Confirmation { return Confirmation{Service: service, Rcvd: "Y"} }
	at := func(i int) time.Time { return queryT0.Add(time.Duration(i) * time.Minute) }
	seed(t, s,
		// QSOs with the US on 20m FT8 are one slot, confirmed or not.
		QSO{StartUTC: at(0), Call: "W1AW", Band: "20m", Mode: "MFSK", Submode: "FT8", DXCC: valid(291)},
		QSO{StartUTC: at(1), Call: "K1ABC", Band: "20m", Mode: "MFSK", Submode: "FT8", DXCC: valid(291)},
		QSO{StartUTC: at(2), Call: "W1AW", Band: "20m", Mode: "MFSK", Submode: "FT8", DXCC: valid(291),
			Confirmations: []Confirmation{rcvd(ServiceLoTW)}},
		QSO{StartUTC: at(3), Call: "G4ABC", Band: "40m", Mode: "CW", DXCC: valid(223),
			Confirmations: []Confirmation{rcvd(ServiceCard), rcvd(ServiceLoTW)}},
		QSO{StartUTC: at(4), Call: "G4ABC", Band: "40m", Mode: "CW", DXCC: valid(223),
			Confirmations: []Confirmation{rcvd(ServiceEQSL), {Service: ServiceCard, Rcvd: "R"}}},
		// No entity.
		QSO{StartUTC: at(5), Call: "W1AW/MM", Band: "20m", Mode: "SSB"},
	)

	got, err := s.Slots(t.Context(), nil)
	require.NoError(t, err)
	assert.Equal(t, []Slot{
		{DXCC: 0, Band: "20m", Mode: "SSB", QSOs: 1},
		{DXCC: 223, Band: "40m", Mode: "CW", QSOs: 2},
		{DXCC: 291, Band: "20m", Mode: "MFSK", Submode: "FT8", QSOs: 3},
	}, got)

	got, err = s.Slots(t.Context(), Filter{DXCC: []int{223}})
	require.NoError(t, err)
	assert.Len(t, got, 1)

	got, err = s.Slots(t.Context(), Filter{DXCC: []int{1}})
	require.NoError(t, err)
	assert.Empty(t, got)
}

func TestSlotsInvalidFilter(t *testing.T) {
	s := newTestStore(t)
	_, err := s.Slots(t.Context(), Filter{Confirmed: Confirmed(99)})
	require.ErrorIs(t, err, ErrInvalidFilter)
}
