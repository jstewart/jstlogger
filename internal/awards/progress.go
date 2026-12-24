package awards

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/jstewart/jstlogger/internal/logbook"
)

// ErrUnknownAward is returned (wrapped) for an award the package does not
// know.
var ErrUnknownAward = errors.New("awards: unknown award")

// Award is an operating award.
type Award int

const (
	// DXCC is ARRL's DX Century Club: 100 DXCC entities.
	DXCC Award = iota
	// WAS is ARRL's Worked All States: the 50 US states.
	WAS
	// WAZ is CQ magazine's Worked All Zones: the 40 CQ zones.
	WAZ
	// WAC is the IARU's Worked All Continents: the six continents other
	// than Antarctica.
	WAC
)

// String returns the award's usual abbreviation, such as "DXCC".
func (a Award) String() string {
	if r, ok := rulesOf[a]; ok {
		return r.name
	}
	return fmt.Sprintf("Award(%d)", int(a))
}

// ParseAward returns the award with the abbreviation s, ignoring case and
// surrounding space, or an error wrapping ErrUnknownAward.
func ParseAward(s string) (Award, error) {
	s = strings.TrimSpace(s)
	for a, r := range rulesOf {
		if strings.EqualFold(r.name, s) {
			return a, nil
		}
	}
	return 0, fmt.Errorf("%w: %q", ErrUnknownAward, s)
}

// Items returns every item the award asks for, in the order Tally lists them:
// entities, states and continents by name, zones by number. Deleted DXCC entities are left
// out. It is nil for an unknown award.
func (a Award) Items() []Item {
	r, ok := rulesOf[a]
	if !ok {
		return nil
	}
	return slices.Clone(r.items())
}

// CountsBand reports whether QSOs on band, ignoring case, count toward the
// award on that band. A band can count toward the award on all bands without
// a single-band award of its own, as 60m does for WAC.
func (a Award) CountsBand(band string) bool {
	r, ok := rulesOf[a]
	band = strings.ToLower(strings.TrimSpace(band))
	return ok && !slices.Contains(r.noBands, band) && !slices.Contains(r.noBandAwards, band)
}

// Item is one thing an award asks you to work: a DXCC entity, a US state or a
// CQ zone.
type Item struct {
	// Key is the item's DXCC entity number, state abbreviation or zone
	// number, such as "291", "CT" or "5".
	Key string
	// Name is the item's name, such as "Connecticut".
	Name string
}

// Progress is how far along an award is.
type Progress struct {
	// Award is the award.
	Award Award
	// Goal is how many confirmed items earn the award for all bands. Awards
	// for one band can need fewer: see the package documentation.
	Goal int
	// Tallies holds a tally of each mode class, Mixed first, over all bands
	// and then for each band with a QSO that counts, lowest band first.
	Tallies []Tally
	// Skipped counts the QSOs that were left out.
	Skipped Skipped
	// SkippedSlots are the slots of the QSOs Skipped counts, in the order
	// they were read, so the QSOs themselves can be found.
	SkippedSlots []SkippedSlot
}

// Tally returns the tally for band, ignoring case, and class. A band of "" is
// all bands. It reports false for a band with no QSO that counts.
func (p Progress) Tally(band string, class Class) (Tally, bool) {
	band = strings.TrimSpace(band)
	i := slices.IndexFunc(p.Tallies, func(t Tally) bool {
		return t.Class == class && strings.EqualFold(t.Band, band)
	})
	if i < 0 {
		return Tally{}, false
	}
	return p.Tallies[i], true
}

// Tally counts an award's items on one band, or all of them, in one mode
// class. An item is confirmed only by a QSO on that band and in that class.
type Tally struct {
	// Band is the ADIF band, "" for all bands.
	Band string
	// Class is the mode class; Mixed is every mode.
	Class Class
	// Worked and Confirmed count the items with a QSO and with a confirmed
	// one. Confirmed items are worked too. Deleted DXCC entities are left
	// out.
	Worked, Confirmed int
	// Missing holds the items with no QSO, and Unconfirmed the ones worked
	// but not confirmed. Entities and states are in order of name, and zones
	// in order of number.
	Missing, Unconfirmed []Item
	// DeletedWorked and DeletedConfirmed count the deleted DXCC entities,
	// which are no longer on the DXCC List. They are 0 for other awards.
	DeletedWorked, DeletedConfirmed int
}

// Skipped counts the QSOs an award's tallies leave out, by reason. QSOs that
// could never count, such as one with Japan for WAS, are in none of them.
type Skipped struct {
	// NoEntity, NoState, NoZone and NoContinent count QSOs whose DXCC
	// entity, US state, CQ zone or continent is missing or not a known one.
	NoEntity, NoState, NoZone, NoContinent int
	// Ineligible counts QSOs the award's rules leave out for their band or
	// for going through a satellite or a repeater.
	Ineligible int
}

// AwardSlotter groups QSOs by what awards count; logbook.Store is one.
type AwardSlotter interface {
	AwardSlots(ctx context.Context, e logbook.Expr) ([]logbook.AwardSlot, error)
}

// CheckProgress returns the progress toward the award a that the QSOs in s
// make. It counts only QSOs made with the station callsigns in stations, or
// every QSO when there are none.
func CheckProgress(ctx context.Context, s AwardSlotter, a Award, stations []string) (Progress, error) {
	r, ok := rulesOf[a]
	if !ok {
		return Progress{}, fmt.Errorf("%w: %d", ErrUnknownAward, int(a))
	}
	slots, err := s.AwardSlots(ctx, logbook.Filter{StationCallsigns: stations})
	if err != nil {
		return Progress{}, fmt.Errorf("awards: %s progress: %w", r.name, err)
	}
	p := Progress{Award: a, Goal: r.goal}
	c := counts{}
	for _, sl := range slots {
		key, why := r.key(sl)
		if why == counted && !r.eligible(sl) {
			why = Ineligible
		}
		if why == counted {
			c.add(sl, key, r.confirmed(sl), r.bandAward(sl.Band))
		} else {
			p.Skipped.add(why, sl.QSOs)
			if why != irrelevant {
				p.SkippedSlots = append(p.SkippedSlots, SkippedSlot{Slot: sl, Reason: why})
			}
		}
	}
	p.Tallies = c.tallies(r.items())
	return p, nil
}

// Reason is why QSOs are left out of an award's tallies.
type Reason int

const (
	// counted means the QSOs are not left out.
	counted Reason = iota
	// irrelevant means the QSOs could never count for the award, such as
	// ones with Japan for WAS. They are in no Skipped count.
	irrelevant
	// NoEntity means the DXCC entity is missing or not a known one.
	NoEntity
	// NoState means a US QSO's state is missing or not one of the 50.
	NoState
	// NoZone means the CQ zone is missing or not a valid one.
	NoZone
	// NoContinent means the continent is missing or not a known one.
	NoContinent
	// Ineligible means the award's rules leave out the band, or QSOs
	// through a satellite or a repeater.
	Ineligible
)

// String returns what r means, such as "no US state".
func (r Reason) String() string {
	switch r {
	case NoEntity:
		return "no DXCC entity"
	case NoState:
		return "no US state"
	case NoZone:
		return "no CQ zone"
	case NoContinent:
		return "no continent"
	case Ineligible:
		return "band, satellite or repeater doesn't count"
	case counted, irrelevant:
	}
	return fmt.Sprintf("Reason(%d)", int(r))
}

// SkippedSlot is a slot of QSOs an award's tallies leave out, and why.
type SkippedSlot struct {
	Slot   logbook.AwardSlot
	Reason Reason
}

// add counts n QSOs left out for the reason why.
func (s *Skipped) add(why Reason, n int) {
	switch why {
	case NoEntity:
		s.NoEntity += n
	case NoState:
		s.NoState += n
	case NoZone:
		s.NoZone += n
	case NoContinent:
		s.NoContinent += n
	case Ineligible:
		s.Ineligible += n
	case counted, irrelevant:
	}
}

// group is what one Tally covers: a band, "" for all bands, and a mode class.
type group struct {
	band  string
	class Class
}

// counts holds the keys of the items worked in each group, and whether each
// is confirmed.
type counts map[group]map[string]bool

// add counts the slot's item in each group the slot belongs to: on its band
// too when bandAward is true.
func (c counts) add(sl logbook.AwardSlot, key string, confirmed, bandAward bool) {
	bands := []string{""}
	if sl.Band != "" && bandAward {
		bands = append(bands, sl.Band)
	}
	classes := []Class{Mixed}
	if class := ClassOf(sl.Mode, sl.Submode); class != Mixed {
		classes = append(classes, class)
	}
	for _, band := range bands {
		for _, class := range classes {
			g := group{band, class}
			if c[g] == nil {
				c[g] = map[string]bool{}
			}
			c[g][key] = c[g][key] || confirmed
		}
	}
}

// tallies returns the tally of every class for all bands and for each band in
// c, given the award's items.
func (c counts) tallies(items []Item) []Tally {
	bands := []string{""}
	for g := range c {
		if g.band != "" && !slices.Contains(bands, g.band) {
			bands = append(bands, g.band)
		}
	}
	slices.SortFunc(bands[1:], logbook.CompareBands)
	out := make([]Tally, 0, len(bands)*len(classes))
	for _, band := range bands {
		for _, class := range classes {
			out = append(out, newTally(group{band, class}, items, c[group{band, class}]))
		}
	}
	return out
}

// newTally returns g's tally of items, given the keys of the worked ones and
// whether each is confirmed. Worked keys that are not in items are deleted
// DXCC entities.
func newTally(g group, items []Item, worked map[string]bool) Tally {
	t := Tally{Band: g.band, Class: g.class}
	for _, it := range items {
		confirmed, ok := worked[it.Key]
		switch {
		case !ok:
			t.Missing = append(t.Missing, it)
			continue
		case confirmed:
			t.Confirmed++
		default:
			t.Unconfirmed = append(t.Unconfirmed, it)
		}
		t.Worked++
	}
	t.DeletedWorked = len(worked) - t.Worked
	for _, confirmed := range worked {
		if confirmed {
			t.DeletedConfirmed++
		}
	}
	t.DeletedConfirmed -= t.Confirmed
	return t
}
