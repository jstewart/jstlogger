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

func TestClassString(t *testing.T) {
	assert.Equal(t, "mixed", Mixed.String())
	assert.Equal(t, "phone", Phone.String())
	assert.Equal(t, "CW", CW.String())
	assert.Equal(t, "digital", Digital.String())
	assert.Equal(t, "Class(9)", Class(9).String())
}

// slots is a logbook with:
//   - the US (291) worked on 20m FT8 and 40m CW, confirmed through LoTW on 20m;
//   - England (223) worked on 20m SSB, confirmed by card;
//   - Canada (1) worked on 20m FT8, unconfirmed;
//   - Abu Ail (2), deleted, worked and confirmed on 20m CW;
//   - QSOs with no entity, and one with a code ADIF does not list.
var slots = []logbook.Slot{
	{DXCC: 0, Band: "20m", Mode: "SSB", QSOs: 3},
	{DXCC: 1, Band: "20m", Mode: "MFSK", Submode: "FT8", QSOs: 1},
	{DXCC: 2, Band: "20m", Mode: "CW", LoTW: true, Card: true, QSOs: 1},
	{DXCC: 223, Band: "20m", Mode: "SSB", Card: true, QSOs: 2},
	{DXCC: 291, Band: "20m", Mode: "MFSK", Submode: "FT8", QSOs: 4},
	{DXCC: 291, Band: "20m", Mode: "MFSK", Submode: "FT8", LoTW: true, QSOs: 1},
	{DXCC: 291, Band: "40m", Mode: "CW", QSOs: 1},
	{DXCC: 999, Band: "20m", Mode: "CW", QSOs: 1},
}

func TestNewDXCC(t *testing.T) {
	d := NewDXCC(slots)

	// Entities are in name order, deleted ones included, unknown codes and
	// QSOs with no entity left out.
	var names []string
	for _, e := range d.Entities {
		names = append(names, e.Name)
	}
	assert.Equal(t, []string{"ABU AIL IS.", "CANADA", "ENGLAND", "UNITED STATES OF AMERICA"}, names)

	us := d.Entities[3]
	assert.Equal(t, 291, us.Code)
	assert.False(t, us.Deleted)
	assert.Equal(t, Status{Worked: true, LoTW: true, QSOs: 6}, us.Mixed)
	assert.Equal(t, Status{Worked: true, LoTW: true, QSOs: 5}, us.Classes[Digital])
	assert.Equal(t, Status{Worked: true, QSOs: 1}, us.Classes[CW])
	assert.Equal(t, Status{}, us.Classes[Phone])
	assert.Equal(t, Status{Worked: true, LoTW: true, QSOs: 5}, us.Bands["20m"])
	assert.Equal(t, Status{Worked: true, QSOs: 1}, us.Bands["40m"])
	assert.True(t, d.Entities[0].Deleted)

	assert.Equal(t, []string{"40m", "20m"}, d.Bands())
	assert.Equal(t, 340, d.Current())
}

func TestDXCCCount(t *testing.T) {
	d := NewDXCC(slots)
	tests := []struct {
		name string
		sel  Selector
		want Counts
	}{
		// The deleted entity does not count.
		{"mixed", Selector{}, Counts{Worked: 3, Confirmed: 2, LoTW: 1, Card: 1}},
		{"phone", Selector{Class: Phone}, Counts{Worked: 1, Confirmed: 1, Card: 1}},
		{"CW", Selector{Class: CW}, Counts{Worked: 1}},
		{"digital", Selector{Class: Digital}, Counts{Worked: 2, Confirmed: 1, LoTW: 1}},
		{"20m", Selector{Band: "20m"}, Counts{Worked: 3, Confirmed: 2, LoTW: 1, Card: 1}},
		{"40m", Selector{Band: "40m"}, Counts{Worked: 1}},
		{"20m CW", Selector{Band: "20m", Class: CW}, Counts{}},
		{"40m CW", Selector{Band: "40m", Class: CW}, Counts{Worked: 1}},
		{"band ignores case", Selector{Band: "20M"}, Counts{Worked: 3, Confirmed: 2, LoTW: 1, Card: 1}},
		{"unworked band", Selector{Band: "6m"}, Counts{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, d.Count(tt.sel))
		})
	}
}

func TestEntityStatus(t *testing.T) {
	us := NewDXCC(slots).Entities[3]
	assert.Equal(t, us.Mixed, us.Status(Selector{}))
	assert.Equal(t, us.Classes[CW], us.Status(Selector{Class: CW}))
	assert.Equal(t, Status{Worked: true, QSOs: 1}, us.Status(Selector{Band: "40M", Class: CW}))
	assert.Equal(t, Status{}, us.Status(Selector{Band: "40m", Class: Digital}))
}

func TestStatusConfirmed(t *testing.T) {
	assert.False(t, Status{Worked: true}.Confirmed())
	assert.True(t, Status{Worked: true, LoTW: true}.Confirmed())
	assert.True(t, Status{Worked: true, Card: true}.Confirmed())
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

func TestLoadDXCC(t *testing.T) {
	f := &fakeSlots{slots: slots}
	d, err := LoadDXCC(t.Context(), f)
	require.NoError(t, err)
	assert.Nil(t, f.got)
	assert.Len(t, d.Entities, 4)

	f.err = errors.New("boom")
	_, err = LoadDXCC(t.Context(), f)
	require.ErrorIs(t, err, f.err)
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
	assert.True(t, Alert{NewMode: true}.Any())
	assert.False(t, Alert{}.Any())
}
