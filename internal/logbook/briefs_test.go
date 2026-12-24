package logbook

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBriefs(t *testing.T) {
	s := newTestStore(t)
	at := func(i int) time.Time { return queryT0.Add(time.Duration(i) * time.Minute) }
	qs := seed(t, s,
		QSO{StartUTC: at(2), Call: "K1ABC", Band: "40m", Mode: "CW", FreqHz: valid[int64](7_030_000), Name: "Bob"},
		QSO{StartUTC: at(0), Call: "W1AW", Band: "20m", Mode: "MFSK", Submode: "FT8", FreqHz: valid[int64](14_074_000)},
		QSO{StartUTC: at(1), Call: "G4ABC", Band: "20m", Mode: "SSB"},
	)

	got, err := s.Briefs(t.Context(), nil)
	require.NoError(t, err)
	want := []QSO{
		{ID: qs[1].ID, StartUTC: at(0), Call: "W1AW", Band: "20m", Mode: "MFSK", Submode: "FT8", FreqHz: valid[int64](14_074_000)},
		{ID: qs[2].ID, StartUTC: at(1), Call: "G4ABC", Band: "20m", Mode: "SSB"},
		{ID: qs[0].ID, StartUTC: at(2), Call: "K1ABC", Band: "40m", Mode: "CW", FreqHz: valid[int64](7_030_000)},
	}
	assert.Equal(t, want, got, "oldest first, with only what checks need")

	got, err = s.Briefs(t.Context(), Filter{Bands: []string{"20m"}})
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, qs[1].ID, got[0].ID)
	assert.Equal(t, qs[2].ID, got[1].ID)

	_, err = s.Briefs(t.Context(), Filter{Confirmed: Confirmed(99)})
	assert.ErrorIs(t, err, ErrInvalidFilter)
}
