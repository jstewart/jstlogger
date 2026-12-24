package logcheck

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jstewart/jstlogger/internal/logbook"
)

// DuplicateWindow is how close in time two QSOs with the same call, band and
// mode must start to look like the same QSO logged twice.
const DuplicateWindow = 15 * time.Minute

// Duplicate reports whether a and b look like the same QSO logged twice:
// the same call, band, mode and submode, ignoring case, starting within
// DuplicateWindow of each other.
func Duplicate(a, b logbook.QSO) bool {
	d := a.StartUTC.Sub(b.StartUTC).Abs()
	return d <= DuplicateWindow && sameContact(a, b)
}

// sameContact reports whether a and b have the same call, band, mode and
// submode, ignoring case.
func sameContact(a, b logbook.QSO) bool {
	return strings.EqualFold(a.Call, b.Call) && strings.EqualFold(a.Band, b.Band) &&
		strings.EqualFold(a.Mode, b.Mode) && strings.EqualFold(a.Submode, b.Submode)
}

// Kind is what is wrong with a QSO.
type Kind int

const (
	// BandMismatch means the logged band, or no band, isn't the band the
	// logged frequency is on.
	BandMismatch Kind = iota + 1
	// OutOfBand means the logged frequency is in no amateur band.
	OutOfBand
	// LikelyDuplicate means another QSO looks like the same one logged
	// twice; see Duplicate.
	LikelyDuplicate
)

// String returns k's name, such as "band_mismatch".
func (k Kind) String() string {
	switch k {
	case BandMismatch:
		return "band_mismatch"
	case OutOfBand:
		return "out_of_band"
	case LikelyDuplicate:
		return "likely_duplicate"
	}
	return fmt.Sprintf("Kind(%d)", int(k))
}

// Problem is something wrong with a QSO.
type Problem struct {
	// QSO is the QSO, with the fields Source.Briefs sets.
	QSO  logbook.QSO
	Kind Kind
	// Of is the ID of the QSO this one looks like a duplicate of, for a
	// LikelyDuplicate.
	Of int64
	// Detail says what is wrong, for the user.
	Detail string
}

// Source reads the QSOs to check; logbook.SQLiteStore is one.
type Source interface {
	Briefs(ctx context.Context, e logbook.Expr) ([]logbook.QSO, error)
}

// Check returns the problems with the QSOs matching e, newest first. A QSO
// is looked for duplicates in the whole log, so one imported twice is found
// even when e matches only the import. A nil e checks every QSO.
func Check(ctx context.Context, src Source, e logbook.Expr) ([]Problem, error) {
	all, err := src.Briefs(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("logcheck: %w", err)
	}
	scoped := all
	if e != nil {
		if scoped, err = src.Briefs(ctx, e); err != nil {
			return nil, fmt.Errorf("logcheck: %w", err)
		}
	}
	inScope := make(map[int64]bool, len(scoped))
	var out []Problem
	for _, q := range scoped {
		inScope[q.ID] = true
		if p, ok := checkBand(q); ok {
			out = append(out, p)
		}
	}
	out = append(out, duplicates(all, inScope)...)
	slices.SortStableFunc(out, func(a, b Problem) int {
		return cmp.Or(b.QSO.StartUTC.Compare(a.QSO.StartUTC), cmp.Compare(b.QSO.ID, a.QSO.ID), cmp.Compare(a.Kind, b.Kind))
	})
	return out, nil
}

// checkBand returns the problem with q's band and frequency, if there is one.
func checkBand(q logbook.QSO) (Problem, bool) {
	if !q.FreqHz.Valid {
		return Problem{}, false
	}
	freq := fmt.Sprintf("%.3f MHz", float64(q.FreqHz.V)/1e6)
	band, ok := logbook.BandForFreq(q.FreqHz.V)
	switch {
	case !ok:
		return Problem{QSO: q, Kind: OutOfBand, Detail: freq + " isn't in any amateur band"}, true
	case strings.EqualFold(band, q.Band):
		return Problem{}, false
	case strings.TrimSpace(q.Band) == "":
		return Problem{QSO: q, Kind: BandMismatch, Detail: "no band is logged; " + freq + " is on " + band}, true
	}
	return Problem{QSO: q, Kind: BandMismatch, Detail: "the band is " + q.Band + ", but " + freq + " is on " + band}, true
}

// duplicates returns the likely duplicates among all, which is oldest
// first, of the QSOs whose IDs are in inScope. Of two duplicates in scope,
// the later one is reported. A QSO is reported once, as the duplicate of
// the earliest QSO it looks like.
func duplicates(all []logbook.QSO, inScope map[int64]bool) []Problem {
	byContact := map[string][]logbook.QSO{}
	for _, q := range all {
		k := strings.ToUpper(strings.Join([]string{q.Call, q.Band, q.Mode, q.Submode}, "\x00"))
		byContact[k] = append(byContact[k], q)
	}
	var out []Problem
	reported := map[int64]bool{}
	report := func(q, other logbook.QSO, when string) {
		if !reported[q.ID] {
			reported[q.ID] = true
			out = append(out, duplicateOf(q, other, when))
		}
	}
	for _, qs := range byContact {
		for i := 1; i < len(qs); i++ {
			prev, cur := qs[i-1], qs[i]
			if !Duplicate(prev, cur) {
				continue
			}
			switch {
			case inScope[cur.ID]:
				report(cur, prev, "earlier")
			case inScope[prev.ID]:
				report(prev, cur, "later")
			}
		}
	}
	return out
}

// duplicateOf returns the problem that q looks like a duplicate of other,
// which started when, earlier or later.
func duplicateOf(q, other logbook.QSO, when string) Problem {
	gap := "within the same minute"
	switch m := int(q.StartUTC.Sub(other.StartUTC).Abs().Round(time.Minute) / time.Minute); m {
	case 0:
	case 1:
		gap = "1 minute " + when
	default:
		gap = fmt.Sprintf("%d minutes %s", m, when)
	}
	return Problem{
		QSO: q, Kind: LikelyDuplicate, Of: other.ID,
		Detail: fmt.Sprintf("same call, band and mode as QSO %d, %s", other.ID, gap),
	}
}
