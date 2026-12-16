package logbook

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCountBy(t *testing.T) {
	s := newTestStore(t)
	seed(t, s,
		QSO{StartUTC: queryT0, Call: "W1AW", Band: "20m", Mode: "MFSK", Submode: "FT4", Country: "United States", Cont: "NA"},
		QSO{StartUTC: queryT0.Add(time.Hour), Call: "K1ABC", Band: "20m", Mode: "FT8", Country: "UNITED STATES", Cont: "NA"},
		QSO{StartUTC: queryT0.AddDate(0, -1, 0), Call: "G4ABC", Band: "160m", Mode: "FT8", Country: "England", Cont: "EU"},
		QSO{StartUTC: queryT0.AddDate(0, 1, 0), Call: "W1AW/MM"},
	)
	month := func(months int) string { return queryT0.AddDate(0, months, 0).Format("2006-01") }
	tests := []struct {
		by   GroupBy
		want []GroupCount
	}{
		{ByBand, []GroupCount{{"20m", 2}, {"", 1}, {"160m", 1}}},
		{ByMode, []GroupCount{{"FT8", 2}, {"", 1}, {"FT4", 1}}},
		{ByCountry, []GroupCount{{"UNITED STATES", 2}, {"", 1}, {"England", 1}}},
		{ByContinent, []GroupCount{{"NA", 2}, {"", 1}, {"EU", 1}}},
		{ByMonth, []GroupCount{{month(-1), 1}, {month(0), 2}, {month(1), 1}}},
	}
	for _, tt := range tests {
		t.Run(string(tt.by), func(t *testing.T) {
			got, err := s.CountBy(t.Context(), nil, tt.by)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}

	got, err := s.CountBy(t.Context(), Filter{Continents: []string{"NA"}}, ByBand)
	require.NoError(t, err)
	assert.Equal(t, []GroupCount{{"20m", 2}}, got)
}

func TestCountByErrors(t *testing.T) {
	s := newTestStore(t)
	_, err := s.CountBy(t.Context(), nil, "call; DROP TABLE qso")
	require.ErrorIs(t, err, ErrInvalidFilter)
	_, err = s.CountBy(t.Context(), Filter{Confirmed: Confirmed(99)}, ByBand)
	require.ErrorIs(t, err, ErrInvalidFilter)
}
