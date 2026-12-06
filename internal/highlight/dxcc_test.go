package highlight

import (
	"errors"
	"image/color"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/jstewart/jstlogger/internal/dxcc"
	"github.com/jstewart/jstlogger/internal/logbook"
	"github.com/jstewart/jstlogger/internal/logbook/mock"
)

// Colors of the DXCC statuses in dxccScheme.
var (
	magenta = color.RGBA{R: 0xff, B: 0xff, A: 0xff}
	orange  = color.RGBA{R: 0xff, G: 0xa5, A: 0xff}
	cyan    = color.RGBA{G: 0xff, B: 0xff, A: 0xff}
)

// dxccScheme is testScheme with colors for the DXCC statuses.
var dxccScheme = Scheme{
	StatusWorked:         {Background: yellow},
	StatusWorkedBandMode: {Foreground: gray},
	StatusNewEntity:      {Background: magenta},
	StatusNewEntityBand:  {Background: orange},
	StatusNewEntityMode:  {Background: cyan},
}

// usEntity is the expression the DXCC check for a US call looks up.
var usEntity = logbook.Filter{DXCC: []int{291}}

// newDXCCTest returns a Highlighter with a DXCC lookup over a mock store.
func newDXCCTest(t *testing.T, scheme Scheme) (*Highlighter, *mock.MockStore) {
	t.Helper()
	store := mock.NewMockStore(gomock.NewController(t))
	h := New(store, scheme, time.Minute, WithDXCC(dxcc.Default()))
	now := time.Date(2026, 11, 25, 12, 0, 0, 0, time.UTC)
	h.now = func() time.Time { return now }
	return h, store
}

func TestStatusOfDXCC(t *testing.T) {
	us20mFT8 := []logbook.Slot{{DXCC: 291, Band: "20m", Mode: "MFSK", Submode: "FT8", QSOs: 1}}
	tests := []struct {
		name       string
		total      int
		band, mode string
		slots      []logbook.Slot
		want       Status
	}{
		{"all-time new one", 0, "20m", "FT8", nil, StatusNewEntity},
		{"new band for the entity", 0, "40m", "FT8", us20mFT8, StatusNewEntityBand},
		{"new mode for the entity", 0, "20m", "CW", us20mFT8, StatusNewEntityMode},
		{"entity worked on band and in mode", 0, "20m", "FT4", us20mFT8, StatusNew},
		{"worked call, new band for the entity", 2, "40m", "FT8", us20mFT8, StatusNewEntityBand},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h, store := newDXCCTest(t, dxccScheme)
			store.EXPECT().Count(anyExpr, k1abc).Return(tt.total, nil)
			if tt.total > 0 {
				store.EXPECT().Count(anyExpr, gomock.Any()).Return(0, nil)
			}
			store.EXPECT().Slots(anyExpr, usEntity).Return(tt.slots, nil)
			got, err := h.statusOf(t.Context(), "K1ABC", tt.band, tt.mode)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestStatusOfDXCCSkipsDuplicates(t *testing.T) {
	h, store := newDXCCTest(t, dxccScheme)
	store.EXPECT().Count(anyExpr, k1abc).Return(1, nil)
	store.EXPECT().Count(anyExpr, onBand).Return(1, nil)
	got, err := h.statusOf(t.Context(), "K1ABC", "20m", "FT8")
	require.NoError(t, err)
	assert.Equal(t, StatusWorkedBandMode, got, "a duplicate is no new slot, so the entity is not looked up")
}

func TestStatusOfDXCCWithoutColorsFallsBack(t *testing.T) {
	h, store := newDXCCTest(t, testScheme)
	store.EXPECT().Count(anyExpr, k1abc).Return(2, nil)
	store.EXPECT().Count(anyExpr, onBand).Return(0, nil)
	store.EXPECT().Slots(anyExpr, usEntity).Return(nil, nil)
	got, err := h.statusOf(t.Context(), "K1ABC", "20m", "FT8")
	require.NoError(t, err)
	assert.Equal(t, StatusWorked, got, "an uncolored DXCC status leaves the call's own")
}

func TestStatusOfDXCCNoEntity(t *testing.T) {
	h, store := newDXCCTest(t, dxccScheme)
	mm := logbook.CallBaseIs{Call: "K1ABC"}
	store.EXPECT().Count(anyExpr, mm).Return(0, nil)
	got, err := h.statusOf(t.Context(), "K1ABC/MM", "20m", "FT8")
	require.NoError(t, err)
	assert.Equal(t, StatusNew, got, "a call in no entity is not checked")
}

func TestStatusOfDXCCError(t *testing.T) {
	h, store := newDXCCTest(t, dxccScheme)
	boom := errors.New("boom")
	store.EXPECT().Count(anyExpr, k1abc).Return(0, nil)
	store.EXPECT().Slots(anyExpr, usEntity).Return(nil, boom)
	_, err := h.statusOf(t.Context(), "K1ABC", "20m", "FT8")
	require.ErrorIs(t, err, boom)
}

func TestStatusOfDXCCPrefixDecidesEntity(t *testing.T) {
	h, store := newDXCCTest(t, dxccScheme)
	// VE3/K1ABC shares K1ABC's base call but is in Canada.
	store.EXPECT().Count(anyExpr, k1abc).Return(0, nil).Times(2)
	store.EXPECT().Slots(anyExpr, usEntity).Return([]logbook.Slot{{DXCC: 291, Band: "20m", Mode: "FT8", QSOs: 1}}, nil)
	store.EXPECT().Slots(anyExpr, logbook.Filter{DXCC: []int{1}}).Return(nil, nil)

	got, err := h.statusOf(t.Context(), "K1ABC", "20m", "FT8")
	require.NoError(t, err)
	assert.Equal(t, StatusNew, got)
	got, err = h.statusOf(t.Context(), "VE3/K1ABC", "20m", "FT8")
	require.NoError(t, err)
	assert.Equal(t, StatusNewEntity, got)
}

func TestLoggedForgetsTheEntity(t *testing.T) {
	h, store := newDXCCTest(t, dxccScheme)
	h.Status(wsjtx, 14_074_000, "FT8")
	w9xyz := logbook.CallBaseIs{Call: "W9XYZ"}
	store.EXPECT().Count(anyExpr, w9xyz).Return(0, nil).Times(2)
	store.EXPECT().Slots(anyExpr, usEntity).Return(nil, nil)
	got, ok, err := h.Decode(t.Context(), wsjtx, "CQ W9XYZ EN52")
	require.NoError(t, err)
	require.True(t, ok)
	assert.Equal(t, Colors{Background: magenta}, got.Colors)

	// Logging K1ABC, in the same entity, makes W9XYZ no longer an ATNO.
	h.Logged("K1ABC")
	store.EXPECT().Slots(anyExpr, usEntity).Return([]logbook.Slot{{DXCC: 291, Band: "20m", Mode: "FT8", QSOs: 1}}, nil)
	got, ok, err = h.Decode(t.Context(), wsjtx, "CQ W9XYZ EN52")
	require.NoError(t, err)
	require.True(t, ok)
	assert.True(t, got.Colors.IsZero(), "the ATNO highlight is cleared")
}

func TestStatusStringDXCC(t *testing.T) {
	assert.Equal(t, "new_entity", StatusNewEntity.String())
	assert.Equal(t, "new_entity_band", StatusNewEntityBand.String())
	assert.Equal(t, "new_entity_mode", StatusNewEntityMode.String())
}
