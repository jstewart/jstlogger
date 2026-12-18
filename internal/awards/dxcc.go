package awards

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/jstewart/jstlogger/internal/adif"
	"github.com/jstewart/jstlogger/internal/logbook"
)

// Class is an award mode class.
type Class int

const (
	// Mixed is every mode. ClassOf returns it for a QSO whose mode is
	// unknown, which is never new in any class.
	Mixed Class = iota
	// Phone is the voice modes: SSB, AM, FM and digital voice, along with
	// the image modes, which ARRL counts as phone.
	Phone
	// CW is Morse code.
	CW
	// Digital is every other mode, such as RTTY, PSK31 and FT8.
	Digital
)

// classes are the mode classes, in the order to list them.
var classes = []Class{Mixed, Phone, CW, Digital}

// String returns the class's name, such as "phone".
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

// ParseClass returns the class named s, as String names it, ignoring case and
// surrounding space, and false when there is none.
func ParseClass(s string) (Class, bool) {
	s = strings.TrimSpace(s)
	i := slices.IndexFunc(classes, func(c Class) bool { return strings.EqualFold(c.String(), s) })
	if i < 0 {
		return Mixed, false
	}
	return classes[i], true
}

// phoneModes are the ADIF modes that count as phone.
var phoneModes = []string{"SSB", "AM", "FM", "DIGITALVOICE", "SSTV", "ATV", "FAX"}

// ClassOf returns the award mode class of a QSO in the ADIF mode and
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

// Slotter groups QSOs into award slots; logbook.Store is one.
type Slotter interface {
	Slots(ctx context.Context, e logbook.Expr) ([]logbook.Slot, error)
}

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
