package indexfmt

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jstewart/jstlogger/internal/logbook"
)

// Default reproduces the built-in index columns: mark, date, time, call,
// mode, RSTs, band, a flexible country column and the station callsign.
const Default = "%Z %-10{%Y-%m-%d} %-5{%H:%M} %-10c %-6m %-5s %-5r %-5b %-*C %-10S"

// ErrSyntax is wrapped by every error Parse returns for a malformed format.
var ErrSyntax = errors.New("syntax error")

// FieldTime is the Item.Field of a %{strftime} expando, whose layout is in
// Item.Time.
const FieldTime byte = '{'

// FieldLoTW is the Item.Field of a %L expando, whose value is "L" when the
// QSO's callsign is a LoTW user (see Row).
const FieldLoTW byte = 'L'

// FieldTags is the Item.Field of a %T expando, whose value is the QSO's
// tags sorted ignoring case and joined with ", " (see FitTags).
const FieldTags byte = 'T'

// Row is the state of a QSO's row that the caller knows and the QSO does
// not.
type Row struct {
	// Marked sets the %Z mark.
	Marked bool
	// LoTW reports whether the QSO's callsign is a known LoTW user, which
	// %L shows.
	LoTW bool
}

// Unit is a distance unit for the %D expando. Its values match the config
// distance_unit strings, so a caller can convert with Unit(s).
type Unit string

const (
	// Km formats distances in kilometers.
	Km Unit = "km"
	// Mi formats distances in international miles.
	Mi Unit = "mi"
)

// FormatDistance formats km in unit, rounded to a whole number and without
// the unit, e.g. "1235". Any unit other than Mi formats kilometers.
func FormatDistance(km float64, unit Unit) string {
	if unit == Mi {
		km = logbook.KmToMiles(km)
	}
	return strconv.FormatFloat(math.Round(km), 'f', 0, 64)
}

// Format is a parsed index format: a sequence of items, each producing one
// header title and one cell value per QSO.
type Format struct {
	// Items are the format's literals and expandos, in order.
	Items []Item
}

// Item is one part of a Format: either literal text or an expando. An Item
// is a literal when Field is 0 (see IsLiteral); then only Literal is set.
// Otherwise Field is the expando letter, or FieldTime for %{...}.
type Item struct {
	// Literal is the text of a literal item, with %% already unescaped.
	Literal string
	// Field is the expando letter, FieldTime, or 0 for a literal.
	Field byte
	// Time is the strftime layout of a FieldTime item.
	Time string
	// Width is the fixed column width in cells, or 0 for natural width (or
	// for a flexible column). %Z and %L with no width are given their
	// intrinsic width of 1.
	Width int
	// Left left-aligns the value in its width; otherwise it is right-aligned.
	Left bool
	// Flex marks the column that takes the remaining width. At most one
	// item in a Format is flexible.
	Flex bool
}

// IsLiteral reports whether it is literal text rather than an expando.
func (it Item) IsLiteral() bool { return it.Field == 0 }

// expando describes one expando letter: its header title and how to get
// its value from a QSO.
type expando struct {
	title string
	value func(q logbook.QSO, unit Unit) string
}

// expandos are the supported expando letters other than Z, L and {, which
// need the mark state, the LoTW state and the strftime layout respectively.
var expandos = map[byte]expando{
	'c': {"Call", func(q logbook.QSO, _ Unit) string { return q.Call }},
	'm': {"Mode", func(q logbook.QSO, _ Unit) string {
		if q.Submode != "" {
			return q.Submode
		}
		return q.Mode
	}},
	's': {"RST S", func(q logbook.QSO, _ Unit) string { return q.RSTSent }},
	'r': {"RST R", func(q logbook.QSO, _ Unit) string { return q.RSTRcvd }},
	'b': {"Band", func(q logbook.QSO, _ Unit) string { return q.Band }},
	'f': {"Freq", func(q logbook.QSO, _ Unit) string {
		if !q.FreqHz.Valid {
			return ""
		}
		return logbook.FormatFreqMHz(q.FreqHz.V)
	}},
	'C': {"Country", func(q logbook.QSO, _ Unit) string { return q.Country }},
	'S': {"Station", func(q logbook.QSO, _ Unit) string { return q.StationCallsign }},
	'o': {"Op", func(q logbook.QSO, _ Unit) string { return q.Operator }},
	'n': {"Name", func(q logbook.QSO, _ Unit) string { return q.Name }},
	'g': {"Grid", func(q logbook.QSO, _ Unit) string { return q.Gridsquare }},
	'D': {"Dist", func(q logbook.QSO, unit Unit) string {
		if !q.DistanceKm.Valid {
			return ""
		}
		return FormatDistance(q.DistanceKm.V, unit)
	}},
	'k': {"Cont", func(q logbook.QSO, _ Unit) string { return q.Cont }},
	'x': {"DXCC", func(q logbook.QSO, _ Unit) string {
		if !q.DXCC.Valid {
			return ""
		}
		return strconv.Itoa(q.DXCC.V)
	}},
	FieldTags: {"Tags", func(q logbook.QSO, _ Unit) string {
		return strings.Join(sortTags(q.Tags), tagSep)
	}},
}

// tagSep separates the tags of a %T value.
const tagSep = ", "

// sortTags returns a copy of tags sorted alphabetically ignoring case, with
// ties broken by the exact text so the order is deterministic.
func sortTags(tags []string) []string {
	out := slices.Clone(tags)
	slices.SortFunc(out, func(a, b string) int {
		return cmp.Or(
			strings.Compare(strings.ToLower(a), strings.ToLower(b)),
			strings.Compare(a, b),
		)
	})
	return out
}

// FitTags formats tags for a %T column width cells wide. The tags are
// sorted as in %T, and as many whole tags as fit are joined with ", ",
// followed by " +N" when N tags are left out, e.g. "pota, sota +3". A tag
// is never split: when not even one fits, FitTags returns "+N" alone, even
// if that is wider than width. No tags gives "", and a width of 0 or less
// is unlimited, giving every tag. Widths are counted in runes, and tags is
// not modified.
func FitTags(tags []string, width int) string {
	sorted := sortTags(tags)
	if width <= 0 {
		return strings.Join(sorted, tagSep)
	}
	for k := len(sorted); k > 0; k-- {
		s := strings.Join(sorted[:k], tagSep)
		if k < len(sorted) {
			s += " +" + strconv.Itoa(len(sorted)-k)
		}
		if utf8.RuneCountInString(s) <= width {
			return s
		}
	}
	if len(sorted) == 0 {
		return ""
	}
	return "+" + strconv.Itoa(len(sorted))
}

// MaxWidth is the widest fixed column width a format can give.
const MaxWidth = 255

// errorf builds an error wrapping ErrSyntax that reports the 1-based
// column of the rune at offset pos.
func errorf(pos int, format string, args ...any) error {
	msg := fmt.Sprintf(format, args...)
	return fmt.Errorf("indexfmt: %s at column %d: %w", msg, pos+1, ErrSyntax)
}

// Parse parses an index format. See the package documentation for the
// syntax. Adjacent literal text, including %%, becomes a single literal
// item. Errors wrap ErrSyntax and name the column of the offending
// character.
func Parse(s string) (Format, error) {
	p := parser{rs: []rune(s)}
	var f Format
	var lit strings.Builder
	flushLit := func() {
		if lit.Len() > 0 {
			f.Items = append(f.Items, Item{Literal: lit.String()})
			lit.Reset()
		}
	}
	for !p.done() {
		if r, ok := p.literal(); ok {
			lit.WriteRune(r)
			continue
		}
		it, err := p.expando()
		if err != nil {
			return Format{}, err
		}
		flushLit()
		f.Items = append(f.Items, it)
	}
	flushLit()
	if !slices.ContainsFunc(f.Items, func(it Item) bool { return !it.IsLiteral() }) {
		return Format{}, fmt.Errorf("indexfmt: no columns: %w", ErrSyntax)
	}
	return f, nil
}

// parser reads an index format from left to right.
type parser struct {
	rs  []rune
	pos int // the next rune to read
	// flex reports that a flexible column has been read.
	flex bool
}

// done reports whether the whole format has been read.
func (p *parser) done() bool { return p.pos >= len(p.rs) }

// accept reads the next rune if it is r, and reports whether it was.
func (p *parser) accept(r rune) bool {
	if p.done() || p.rs[p.pos] != r {
		return false
	}
	p.pos++
	return true
}

// literal reads one rune of literal text, with %% giving %. It reads
// nothing and returns false at an expando.
func (p *parser) literal() (rune, bool) {
	r := p.rs[p.pos]
	if r == '%' {
		if p.pos+1 >= len(p.rs) || p.rs[p.pos+1] != '%' {
			return 0, false
		}
		p.pos++
	}
	p.pos++
	return r, true
}

// expando reads an expando, from its % to its letter or closing brace.
func (p *parser) expando() (Item, error) {
	start := p.pos
	p.pos++
	it := Item{Left: p.accept('-'), Flex: p.accept('*')}
	if !it.Flex {
		w, err := p.width(start)
		if err != nil {
			return Item{}, err
		}
		it.Width = w
	}
	if p.done() {
		return Item{}, errorf(start, "lone %%")
	}
	if it.Flex {
		if p.flex {
			return Item{}, errorf(start, "more than one flexible column")
		}
		p.flex = true
	}
	if err := p.field(&it, start); err != nil {
		return Item{}, err
	}
	return it, nil
}

// width reads the width of the expando that starts at start, or returns 0
// when it gives none.
func (p *parser) width(start int) (int, error) {
	from := p.pos
	for !p.done() && p.rs[p.pos] >= '0' && p.rs[p.pos] <= '9' {
		p.pos++
	}
	if p.pos == from {
		return 0, nil
	}
	digits := string(p.rs[from:p.pos])
	w, err := strconv.Atoi(digits)
	if err != nil || w > MaxWidth {
		return 0, errorf(start, "width %s is more than %d", digits, MaxWidth)
	}
	if w == 0 {
		return 0, errorf(start, "zero width")
	}
	return w, nil
}

// field reads the letter, or the {layout}, of the expando that starts at
// start, and sets the fields of it that depend on it.
func (p *parser) field(it *Item, start int) error {
	c := p.rs[p.pos]
	p.pos++
	switch {
	case c == '{':
		end := slices.Index(p.rs[p.pos:], '}')
		if end < 0 {
			return errorf(p.pos-1, "unterminated {")
		}
		layout := string(p.rs[p.pos : p.pos+end])
		if err := checkStrftime(layout, p.pos); err != nil {
			return err
		}
		it.Field = FieldTime
		it.Time = layout
		p.pos += end + 1
	case c == 'Z' || c == rune(FieldLoTW):
		it.Field = byte(c)
		if it.Width == 0 && !it.Flex {
			it.Width = 1
		}
	case c < 0x80 && expandos[byte(c)].value != nil:
		it.Field = byte(c)
	default:
		return errorf(start, "unknown expando %q", "%"+string(c))
	}
	return nil
}

// Has reports whether f has an expando with the given Field, such as
// FieldLoTW.
func (f Format) Has(field byte) bool {
	return slices.ContainsFunc(f.Items, func(it Item) bool { return !it.IsLiteral() && it.Field == field })
}

// Titles returns the header title of each item, in order. A literal's
// title is its text.
func (f Format) Titles() []string {
	out := make([]string, len(f.Items))
	for i, it := range f.Items {
		switch {
		case it.IsLiteral():
			out[i] = it.Literal
		case it.Field == 'Z':
			out[i] = ""
		case it.Field == FieldLoTW:
			out[i] = "L"
		case it.Field == FieldTime:
			if timeOnly(it.Time) {
				out[i] = "Time"
			} else {
				out[i] = "Date"
			}
		default:
			out[i] = expandos[it.Field].title
		}
	}
	return out
}

// Values returns the cell value of each item for q, in order. A literal's
// value is its text. row sets the %Z mark and %L, which is "L" for a LoTW
// user and "" otherwise, and unit is the unit of %D; any unit other than Mi
// formats kilometers. Times are formatted in UTC. Values are not padded or
// truncated to the item widths.
func (f Format) Values(q logbook.QSO, row Row, unit Unit) []string {
	out := make([]string, len(f.Items))
	for i, it := range f.Items {
		switch {
		case it.IsLiteral():
			out[i] = it.Literal
		case it.Field == 'Z':
			out[i] = " "
			if row.Marked {
				out[i] = "*"
			}
		case it.Field == FieldLoTW:
			if row.LoTW {
				out[i] = "L"
			}
		case it.Field == FieldTime:
			out[i] = strftime(q.StartUTC.UTC(), it.Time)
		default:
			if e, ok := expandos[it.Field]; ok {
				out[i] = e.value(q, unit)
			}
		}
	}
	return out
}
