package pattern

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/jstewart/jstlogger/internal/logbook"
)

// ErrSyntax is wrapped by every error Parse returns for a malformed pattern.
var ErrSyntax = errors.New("syntax error")

// Parse parses a mutt-style pattern into a logbook expression. See the
// package documentation for the syntax. A single term is returned as is;
// runs of ANDed or ORed terms become a flat logbook.And or logbook.Or, and
// parentheses only group. Errors wrap ErrSyntax.
func Parse(s string) (logbook.Expr, error) {
	if v := strings.TrimSpace(s); v != "" && !strings.ContainsAny(v, syntaxRunes) {
		return defaultFields(v), nil
	}
	p := parser{src: []rune(s)}
	e, err := p.parseExpr()
	if err != nil {
		return nil, err
	}
	if e == nil {
		return nil, p.emptyOperand()
	}
	if p.peek() == ')' {
		return nil, p.errorf(p.pos, "unbalanced )")
	}
	return e, nil
}

// syntaxRunes are the runes that make input a pattern rather than a bare
// value for the default fields.
const syntaxRunes = `~!|()"'`

// defaultFields matches v against the default fields, as if typed as
// ~c v | ~b v | ~m v | ~C v | ~s v | ~o v. Unlike ~o, a v that is not a
// continent code is no error; it just matches no continent.
func defaultFields(v string) logbook.Expr {
	return logbook.Or{
		logbook.CallContains{Call: v},
		logbook.Filter{Bands: []string{v}},
		logbook.ModeIs{Mode: v},
		logbook.Filter{Countries: []string{v}},
		logbook.Filter{States: []string{v}},
		logbook.Filter{Continents: []string{v}},
	}
}

// continents are the ADIF continent codes ~o accepts.
var continents = []string{"AF", "AN", "AS", "EU", "NA", "OC", "SA"}

// qslServices are the confirmation services ~Q and ~S accept.
var qslServices = []string{logbook.ServiceCard, logbook.ServiceEQSL, logbook.ServiceLoTW, logbook.ServiceClubLog}

// eof is returned by peek at the end of the input.
const eof rune = -1

// parser holds the state of a single Parse call. It scans runes directly,
// so positions are rune offsets and error columns count characters.
type parser struct {
	src []rune
	pos int
}

// errorf builds an error wrapping ErrSyntax that reports the 1-based
// column of the rune at offset pos.
func (p *parser) errorf(pos int, format string, args ...any) error {
	msg := fmt.Sprintf(format, args...)
	return fmt.Errorf("pattern: %s at column %d: %w", msg, pos+1, ErrSyntax)
}

// skipSpace advances past whitespace.
func (p *parser) skipSpace() {
	for p.pos < len(p.src) && unicode.IsSpace(p.src[p.pos]) {
		p.pos++
	}
}

// peek skips whitespace and returns the next rune without consuming it, or
// eof at the end of the input.
func (p *parser) peek() rune {
	p.skipSpace()
	if p.pos >= len(p.src) {
		return eof
	}
	return p.src[p.pos]
}

// emptyOperand explains why no operand starts at the current position,
// where the grammar requires one.
func (p *parser) emptyOperand() error {
	switch p.peek() {
	case eof:
		return p.errorf(p.pos, "empty pattern")
	case ')':
		return p.errorf(p.pos, "unbalanced )")
	default: // '|', the only other rune that ends an AND run.
		return p.errorf(p.pos, "dangling |")
	}
}

// parseExpr parses andExpr ('|' andExpr)*. It returns nil without an error
// when no operand starts here, so callers can describe what is missing.
func (p *parser) parseExpr() (logbook.Expr, error) {
	first, err := p.parseAnd()
	if err != nil || first == nil {
		return nil, err
	}
	terms := []logbook.Expr{first}
	for p.peek() == '|' {
		bar := p.pos
		p.pos++
		next, err := p.parseAnd()
		if err != nil {
			return nil, err
		}
		if next == nil {
			return nil, p.errorf(bar, "dangling |")
		}
		terms = append(terms, next)
	}
	if len(terms) == 1 {
		return first, nil
	}
	return logbook.Or(terms), nil
}

// parseAnd parses a run of one or more juxtaposed unaries, ending at the end
// of the input, '|' or ')'. It returns nil without an error when the run is
// empty.
func (p *parser) parseAnd() (logbook.Expr, error) {
	var terms []logbook.Expr
	for {
		switch p.peek() {
		case eof, '|', ')':
			switch len(terms) {
			case 0:
				return nil, nil
			case 1:
				return terms[0], nil
			default:
				return logbook.And(terms), nil
			}
		}
		u, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		terms = append(terms, u)
	}
}

// parseUnary parses '!' unary, '(' expr ')' or a term. The caller has
// checked that the next rune can start one of them or is a bare word.
func (p *parser) parseUnary() (logbook.Expr, error) {
	start := p.pos
	switch p.peek() {
	case '!':
		p.pos++
		switch p.peek() {
		case eof, '|', ')':
			return nil, p.errorf(start, "dangling !")
		}
		x, err := p.parseUnary()
		if err != nil {
			return nil, err
		}
		return logbook.Not{X: x}, nil
	case '(':
		p.pos++
		switch p.peek() {
		case ')':
			return nil, p.errorf(start, "empty ()")
		case eof:
			return nil, p.errorf(start, "unbalanced (")
		}
		e, err := p.parseExpr()
		if err != nil {
			return nil, err
		}
		if e == nil {
			// Only '|' can stop an operand here; ')' and eof were checked.
			return nil, p.emptyOperand()
		}
		if p.peek() != ')' {
			return nil, p.errorf(start, "unbalanced (")
		}
		p.pos++
		return e, nil
	case '~':
		return p.parseTerm()
	default:
		return nil, p.errorf(start, "expected ~ term, found %q", p.src[start])
	}
}

// parseTerm parses '~' LETTER [value]; the next rune is '~'.
func (p *parser) parseTerm() (logbook.Expr, error) {
	start := p.pos
	p.pos++
	if p.pos >= len(p.src) || unicode.IsSpace(p.src[p.pos]) {
		return nil, p.errorf(start, "~ needs a term letter")
	}
	letter := p.src[p.pos]
	p.pos++
	name := "~" + string(letter)

	switch letter {
	case 'A':
		return logbook.All{}, nil
	case 'Q', 'S':
		return p.parseQSLTerm(start, letter)
	case 'c', 'b', 'm', 'y', 'd', 'C', 'D', 's', 'o':
	default:
		return nil, p.errorf(start, "unknown term %s", name)
	}

	value, err := p.parseValue()
	if err != nil {
		return nil, err
	}
	if value == "" {
		return nil, p.errorf(start, "%s needs a value", name)
	}

	switch letter {
	case 'c':
		return logbook.CallContains{Call: value}, nil
	case 'b':
		return logbook.Filter{Bands: []string{value}}, nil
	case 'm':
		return logbook.ModeIs{Mode: value}, nil
	case 'y':
		return logbook.Filter{Tags: []string{value}}, nil
	case 'C':
		return logbook.Filter{Countries: []string{value}}, nil
	case 'D':
		// A mistyped code would quietly match nothing, so reject it.
		code, err := strconv.Atoi(value)
		if err != nil || code <= 0 {
			return nil, p.errorf(start, "%s: want a DXCC entity code such as 291, got %q", name, value)
		}
		return logbook.Filter{DXCC: []int{code}}, nil
	case 's':
		return logbook.Filter{States: []string{value}}, nil
	case 'o':
		// A mistyped continent would quietly match nothing, so reject it.
		if !slices.Contains(continents, strings.ToUpper(value)) {
			return nil, p.errorf(start, "%s: unknown continent %q, want one of %s",
				name, value, strings.Join(continents, ", "))
		}
		return logbook.Filter{Continents: []string{value}}, nil
	default: // 'd'
		f, err := parseDateRange(value)
		if err != nil {
			return nil, fmt.Errorf("pattern: %s at column %d: %w", name, start+1, err)
		}
		return f, nil
	}
}

// parseQSLTerm parses the optional service after ~Q or ~S, which starts at
// start. A following term, operator, parenthesis or the end of the input
// means any service.
func (p *parser) parseQSLTerm(start int, letter rune) (logbook.Expr, error) {
	name := "~" + string(letter)
	var service string
	switch p.peek() {
	case eof, '|', '(', ')', '~', '!':
	default:
		value, err := p.parseValue()
		if err != nil {
			return nil, err
		}
		// A mistyped service would quietly match nothing, so reject it.
		service = strings.ToLower(strings.TrimSpace(value))
		if !slices.Contains(qslServices, service) {
			return nil, p.errorf(start, "%s: unknown service %q, want one of %s",
				name, value, strings.Join(qslServices, ", "))
		}
	}
	if letter == 'Q' {
		return logbook.QSLRcvd{Service: service}, nil
	}
	return logbook.QSLSent{Service: service}, nil
}

// parseValue parses an optional term value after optional whitespace: a
// quoted string or a bare word. It returns "" when there is none.
func (p *parser) parseValue() (string, error) {
	switch q := p.peek(); q {
	case eof:
		return "", nil
	case '"', '\'':
		return p.parseQuoted(q)
	}
	start := p.pos
	for p.pos < len(p.src) {
		r := p.src[p.pos]
		if unicode.IsSpace(r) || r == '(' || r == ')' || r == '|' {
			break
		}
		p.pos++
	}
	return string(p.src[start:p.pos]), nil
}

// parseQuoted parses a string quoted with q, which is the next rune. A
// backslash escapes the rune after it.
func (p *parser) parseQuoted(q rune) (string, error) {
	start := p.pos
	p.pos++
	var b strings.Builder
	for p.pos < len(p.src) {
		r := p.src[p.pos]
		p.pos++
		switch {
		case r == q:
			return b.String(), nil
		case r == '\\' && p.pos < len(p.src):
			b.WriteRune(p.src[p.pos])
			p.pos++
		default:
			b.WriteRune(r)
		}
	}
	return "", p.errorf(start, "unterminated %c quote", q)
}
