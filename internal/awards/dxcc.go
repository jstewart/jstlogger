package awards

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/jstewart/jstlogger/internal/adif"
	"github.com/jstewart/jstlogger/internal/dxcc"
	"github.com/jstewart/jstlogger/internal/logbook"
)

// Class is a DXCC mode class.
type Class int

const (
	// Mixed is every mode. ClassOf returns it for a QSO whose mode is
	// unknown, which counts toward the mixed award only.
	Mixed Class = iota
	// Phone is the voice modes: SSB, AM, FM and digital voice, along with
	// the image modes, which ARRL counts as phone.
	Phone
	// CW is Morse code.
	CW
	// Digital is every other mode, such as RTTY, PSK31 and FT8.
	Digital
)

// Classes are the mode classes, mixed first.
var Classes = []Class{Mixed, Phone, CW, Digital}

// String returns the class's name, as the awards screen shows it.
func (c Class) String() string {
	switch c {
	case Mixed:
		return "mixed"
	case Phone:
		return "phone"
	case CW:
		return "CW"
	case Digital:
		return "digital"
	}
	return fmt.Sprintf("Class(%d)", int(c))
}

// phoneModes are the ADIF modes that count as phone.
var phoneModes = []string{"SSB", "AM", "FM", "DIGITALVOICE", "SSTV", "ATV", "FAX"}

// ClassOf returns the DXCC mode class of a QSO in the ADIF mode and
// submode, ignoring case: Mixed when both are unknown. The mode decides,
// as a submode belongs to its mode's class. Either may be given as the
// other, as a program such as WSJT-X names a submode (USB, PCW) where a
// mode belongs, and a submode stands for its mode when there is no mode.
func ClassOf(mode, submode string) Class {
	name := strings.TrimSpace(mode)
	if name == "" {
		name = strings.TrimSpace(submode)
	}
	if name == "" {
		return Mixed
	}
	if m := adif.ModeOf(name); m != "" {
		name = m
	}
	switch name = strings.ToUpper(name); {
	case name == "CW":
		return CW
	case slices.Contains(phoneModes, name):
		return Phone
	}
	return Digital
}

// Status is how an entity stands, overall or on a band or in a mode
// class.
type Status struct {
	// Worked reports whether there is a QSO.
	Worked bool
	// LoTW and Card report whether a QSO is confirmed through LoTW, and by
	// paper card.
	LoTW, Card bool
	// QSOs is the number of QSOs.
	QSOs int
}

// Confirmed reports whether a QSO is confirmed in a way the award accepts.
func (s Status) Confirmed() bool { return s.LoTW || s.Card }

// add counts the QSOs of sl.
func (s *Status) add(sl logbook.Slot) {
	s.Worked = true
	s.LoTW = s.LoTW || sl.LoTW
	s.Card = s.Card || sl.Card
	s.QSOs += sl.QSOs
}

// Selector picks a DXCC slot: a band, "" for every band, and a mode class,
// Mixed for every mode.
type Selector struct {
	Band  string
	Class Class
}

// Entity is the progress toward one DXCC entity.
type Entity struct {
	// Code is the ADIF DXCC entity code.
	Code int
	// Name is the entity's name, as ADIF gives it.
	Name string
	// Deleted reports whether the entity is deleted, and so left out of
	// the current totals.
	Deleted bool
	// Mixed is how the entity stands overall.
	Mixed Status
	// Classes is how it stands in each mode class other than Mixed, and
	// Bands on each band, keyed by lower-case band name. A class or band
	// without QSOs is absent.
	Classes map[Class]Status
	Bands   map[string]Status
	// slots holds how it stands on each band in each mode class, Mixed
	// included.
	slots map[Selector]Status
}

// Status returns how the entity stands in the slot sel picks.
func (e Entity) Status(sel Selector) Status {
	sel.Band = strings.ToLower(sel.Band)
	switch {
	case sel.Band == "" && sel.Class == Mixed:
		return e.Mixed
	case sel.Band == "":
		return e.Classes[sel.Class]
	case sel.Class == Mixed:
		return e.Bands[sel.Band]
	}
	return e.slots[sel]
}

// add counts the QSOs of sl, which are with the entity.
func (e *Entity) add(sl logbook.Slot) {
	band := strings.ToLower(strings.TrimSpace(sl.Band))
	class := ClassOf(sl.Mode, sl.Submode)
	e.Mixed.add(sl)
	if class != Mixed {
		s := e.Classes[class]
		s.add(sl)
		e.Classes[class] = s
	}
	if band == "" {
		return
	}
	s := e.Bands[band]
	s.add(sl)
	e.Bands[band] = s
	for _, c := range []Class{Mixed, class} {
		k := Selector{Band: band, Class: c}
		s := e.slots[k]
		s.add(sl)
		e.slots[k] = s
	}
}

// Counts is the number of current entities worked and confirmed in a slot.
type Counts struct {
	// Worked is the number of entities worked.
	Worked int
	// Confirmed is the number confirmed through LoTW or by card, and LoTW
	// and Card the number confirmed through each.
	Confirmed, LoTW, Card int
}

// DXCC is the progress toward ARRL's DXCC award.
type DXCC struct {
	// Entities are the entities worked, deleted ones included, in name
	// order.
	Entities []Entity
}

// Slotter groups QSOs into award slots; logbook.Store is one.
type Slotter interface {
	Slots(ctx context.Context, e logbook.Expr) ([]logbook.Slot, error)
}

// LoadDXCC returns the progress toward DXCC of the QSOs in s.
func LoadDXCC(ctx context.Context, s Slotter) (DXCC, error) {
	slots, err := s.Slots(ctx, nil)
	if err != nil {
		return DXCC{}, fmt.Errorf("awards: load DXCC: %w", err)
	}
	return NewDXCC(slots), nil
}

// NewDXCC returns the progress toward DXCC of the QSOs in slots. QSOs with
// no entity, or with a code ADIF does not list, are left out.
func NewDXCC(slots []logbook.Slot) DXCC {
	byCode := map[int]*Entity{}
	for _, sl := range slots {
		name, ok := dxcc.EntityName(sl.DXCC)
		if !ok {
			continue
		}
		e := byCode[sl.DXCC]
		if e == nil {
			e = &Entity{
				Code: sl.DXCC, Name: name, Deleted: dxcc.Deleted(sl.DXCC),
				Classes: map[Class]Status{}, Bands: map[string]Status{}, slots: map[Selector]Status{},
			}
			byCode[sl.DXCC] = e
		}
		e.add(sl)
	}
	var d DXCC
	for _, e := range byCode {
		d.Entities = append(d.Entities, *e)
	}
	slices.SortFunc(d.Entities, func(a, b Entity) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Code, b.Code))
	})
	return d
}

// Count returns the number of current entities worked and confirmed in
// the slot sel picks.
func (d DXCC) Count(sel Selector) Counts {
	var c Counts
	for _, e := range d.Entities {
		if e.Deleted {
			continue
		}
		s := e.Status(sel)
		if !s.Worked {
			continue
		}
		c.Worked++
		if s.Confirmed() {
			c.Confirmed++
		}
		if s.LoTW {
			c.LoTW++
		}
		if s.Card {
			c.Card++
		}
	}
	return c
}

// Bands returns the bands with QSOs with an entity, lower-cased, lowest
// frequency first.
func (d DXCC) Bands() []string {
	set := map[string]bool{}
	for _, e := range d.Entities {
		for b := range e.Bands {
			set[b] = true
		}
	}
	return slices.SortedFunc(maps.Keys(set), logbook.CompareBands)
}

// Current returns the number of current DXCC entities, the most there is
// to work.
func (DXCC) Current() int { return len(dxcc.CurrentEntities()) }

// Alert is what a QSO on a band and in a mode would add toward DXCC.
type Alert struct {
	// NewEntity reports that the entity has never been worked: an all-time
	// new one (ATNO). It is new on every band and in every mode too, which
	// NewBand and NewMode leave unsaid.
	NewEntity bool
	// NewBand reports that the entity has not been worked on the band, and
	// NewMode that it has not been worked in the mode's class.
	NewBand, NewMode bool
}

// Any reports whether the QSO would add anything.
func (a Alert) Any() bool { return a.NewEntity || a.NewBand || a.NewMode }

// Badges returns the alert's badges as the New QSO screen shows them.
func (a Alert) Badges() []string {
	if a.NewEntity {
		return []string{"ATNO"}
	}
	var out []string
	if a.NewBand {
		out = append(out, "new DXCC band")
	}
	if a.NewMode {
		out = append(out, "new DXCC mode")
	}
	return out
}

// CheckDXCC returns what a QSO with the entity code on band and in mode
// would add toward DXCC, given the QSOs in s. A band or mode that is "" is
// never new. The QSO with ID exclude, one being edited, is left out when
// exclude is not 0, as it is not an earlier QSO.
func CheckDXCC(ctx context.Context, s Slotter, code int, band, mode string, exclude int64) (Alert, error) {
	var e logbook.Expr = logbook.Filter{DXCC: []int{code}}
	if exclude != 0 {
		e = logbook.And{e, logbook.Not{X: logbook.Filter{IDs: []int64{exclude}}}}
	}
	slots, err := s.Slots(ctx, e)
	if err != nil {
		return Alert{}, fmt.Errorf("awards: check DXCC %d: %w", code, err)
	}
	if len(slots) == 0 {
		return Alert{NewEntity: true}, nil
	}
	band = strings.TrimSpace(band)
	class := ClassOf(mode, "")
	a := Alert{NewBand: band != "", NewMode: class != Mixed}
	for _, sl := range slots {
		if strings.EqualFold(strings.TrimSpace(sl.Band), band) {
			a.NewBand = false
		}
		if ClassOf(sl.Mode, sl.Submode) == class {
			a.NewMode = false
		}
	}
	return a, nil
}
