package awards

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/logbook"
)

func TestClassOf(t *testing.T) {
	tests := []struct {
		mode, submode string
		want          Class
	}{
		{"CW", "", CW},
		{"cw", "PCW", CW},
		{"SSB", "USB", Phone},
		{"AM", "", Phone},
		{"FM", "", Phone},
		{"DIGITALVOICE", "FREEDV", Phone},
		{"SSTV", "", Phone},
		{"MFSK", "FT8", Digital},
		{"FT8", "", Digital},
		{"RTTY", "", Digital},
		{"PSK", "PSK31", Digital},
		{"USB", "", Phone},
		{"", "USB", Phone},
		{"", "FT4", Digital},
		{"PCW", "", CW},
		{"NEWMODE", "", Digital},
		{" ", "", Mixed},
		{"", "", Mixed},
	}
	for _, tt := range tests {
		t.Run(tt.mode+"/"+tt.submode, func(t *testing.T) {
			assert.Equal(t, tt.want, ClassOf(tt.mode, tt.submode))
		})
	}
}

// fakeSlots is a Slotter that returns slots, recording the expression it
// was asked for.
type fakeSlots struct {
	slots []logbook.Slot
	err   error
	got   logbook.Expr
}

func (f *fakeSlots) Slots(_ context.Context, e logbook.Expr) ([]logbook.Slot, error) {
	f.got = e
	return f.slots, f.err
}

func TestCheckDXCC(t *testing.T) {
	us := []logbook.Slot{
		{DXCC: 291, Band: "20m", Mode: "MFSK", Submode: "FT8", QSOs: 4},
		{DXCC: 291, Band: "40m", Mode: "CW", QSOs: 1},
	}
	tests := []struct {
		name       string
		slots      []logbook.Slot
		band, mode string
		want       Alert
	}{
		{"all-time new one", nil, "20m", "FT8", Alert{NewEntity: true}},
		{"worked on band and in mode class", us, "20m", "FT4", Alert{}},
		{"new band", us, "17m", "FT8", Alert{NewBand: true}},
		{"new mode", us, "20m", "SSB", Alert{NewMode: true}},
		{"new band and mode", us, "15m", "SSB", Alert{NewBand: true, NewMode: true}},
		{"band ignores case", us, "40M", "CW", Alert{}},
		{"no band", us, "", "SSB", Alert{NewMode: true}},
		{"no mode", us, "17m", "", Alert{NewBand: true}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := &fakeSlots{slots: tt.slots}
			got, err := CheckDXCC(t.Context(), f, 291, tt.band, tt.mode, 0)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
			assert.Equal(t, logbook.Filter{DXCC: []int{291}}, f.got)
		})
	}
}

func TestCheckDXCCExclude(t *testing.T) {
	f := &fakeSlots{}
	_, err := CheckDXCC(t.Context(), f, 291, "20m", "FT8", 7)
	require.NoError(t, err)
	assert.Equal(t, logbook.And{
		logbook.Filter{DXCC: []int{291}},
		logbook.Not{X: logbook.Filter{IDs: []int64{7}}},
	}, f.got)
}

func TestCheckDXCCError(t *testing.T) {
	f := &fakeSlots{err: errors.New("boom")}
	_, err := CheckDXCC(t.Context(), f, 291, "20m", "FT8", 0)
	require.ErrorIs(t, err, f.err)
}

func TestAlertBadges(t *testing.T) {
	assert.Empty(t, Alert{}.Badges())
	assert.Equal(t, []string{"ATNO"}, Alert{NewEntity: true}.Badges())
	assert.Equal(t, []string{"new DXCC band", "new DXCC mode"}, Alert{NewBand: true, NewMode: true}.Badges())
}

func TestClassString(t *testing.T) {
	var names []string
	for _, c := range classes {
		names = append(names, c.String())
	}
	assert.Equal(t, []string{"mixed", "phone", "CW", "digital"}, names)
	assert.Equal(t, "Class(9)", Class(9).String())
}
