package adif

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Parse reads a complete ADI file. A leading UTF-8 byte order mark is
// ignored. The file has a header when it starts with text other than '<', or
// with blank text followed later by <EOH>. Malformed input is reported as a
// *ParseError.
func Parse(r io.Reader) (File, error) {
	data, err := io.ReadAll(r)
	if err != nil {
		return File{}, fmt.Errorf("adif: read input: %w", err)
	}
	p := parser{data: data}
	return p.parse()
}

// parser holds the state of a single Parse call.
type parser struct {
	data     []byte
	pos      int
	inHeader bool
	file     File
	cur      Record
}

// recordNum returns the number used in errors for the record being parsed:
// 0 in the header, otherwise the 1-based index of the current record.
func (p *parser) recordNum() int {
	if p.inHeader {
		return 0
	}
	return len(p.file.Records) + 1
}

// fail builds a *ParseError for the current record.
func (p *parser) fail(field string, err error) error {
	return &ParseError{Record: p.recordNum(), Field: field, Err: err}
}

// parse walks the input tag by tag, filling p.file.
func (p *parser) parse() (File, error) {
	p.data = bytes.TrimPrefix(p.data, utf8BOM)
	if len(p.data) > 0 && p.data[0] != '<' {
		end := bytes.IndexByte(p.data, '<')
		if end < 0 {
			end = len(p.data)
		}
		p.pos = end
		// Some programs write blank lines before a headerless file; only
		// treat blank leading text as a header when an <EOH> follows.
		preamble := bytes.TrimSpace(p.data[:end])
		if len(preamble) > 0 || hasEOH(p.data) {
			p.inHeader = true
			p.file.Header = &Header{Preamble: string(preamble)}
		}
	}

	for {
		i := bytes.IndexByte(p.data[p.pos:], '<')
		if i < 0 {
			break
		}
		if err := p.tag(p.pos + i); err != nil {
			return File{}, err
		}
	}

	if p.inHeader {
		return File{}, p.fail("", ErrMissingEOH)
	}
	if len(p.cur) > 0 {
		return File{}, p.fail("", ErrTruncated)
	}
	return p.file, nil
}

// tag parses the tag starting at data[start] (a '<') and, for a data
// specifier, the value that follows it. It advances p.pos past both.
func (p *parser) tag(start int) error {
	n := bytes.IndexByte(p.data[start:], '>')
	if n < 0 {
		return p.fail("", errors.New("unterminated tag"))
	}
	end := start + n
	parts := strings.Split(string(p.data[start+1:end]), ":")
	name := strings.ToUpper(parts[0])
	p.pos = end + 1

	if len(parts) == 1 {
		return p.marker(name)
	}
	if name == "" {
		return p.fail("", errors.New("empty field name"))
	}
	if strings.ContainsAny(name, " \t\r\n") {
		return p.fail("", fmt.Errorf("invalid field name %q", parts[0]))
	}
	if len(parts) > 3 {
		return p.fail(name, fmt.Errorf("malformed data specifier %q", p.data[start:end+1]))
	}
	length, err := strconv.ParseUint(parts[1], 10, 0)
	if err != nil {
		return p.fail(name, fmt.Errorf("invalid length %q: %w", parts[1], err))
	}
	if length > uint64(len(p.data)-p.pos) {
		return p.fail(name, fmt.Errorf("length %d runs past end of input", length))
	}
	if _, dup := p.cur.Get(name); dup {
		return p.fail(name, errors.New("duplicate field"))
	}
	end, ok := p.valueEnd(int(length))
	if !ok {
		return p.fail(name, fmt.Errorf("%w: length %d", ErrLengthMismatch, length))
	}
	p.cur = append(p.cur, Field{Name: name, Value: string(p.data[p.pos:end])})
	p.pos = end
	return nil
}

// valueEnd returns where the value of the given length starting at p.pos
// ends, and false if the length cannot be trusted.
//
// ADIF counts a length in bytes, but some programs may count characters,
// which reads a non-ASCII value short and leaves the rest of it before the
// next tag. So a value with non-ASCII bytes is read in bytes when that
// reading fits, and otherwise in characters when that reading fits. A
// reading fits when it doesn't split a UTF-8 character and the text after
// it, up to the next tag, is blank or a comment starting "//" (as LoTW
// writes). When both fit they differ only by blanks. When neither fits, the
// value would be cut short, so false is returned. A value that is not UTF-8
// at all is read in bytes.
func (p *parser) valueEnd(length int) (int, bool) {
	byteEnd := p.pos + length
	if isASCII(p.data[p.pos:byteEnd]) {
		return byteEnd, true
	}
	if !splitsRune(p.data, byteEnd) && p.endsValue(byteEnd) {
		return byteEnd, true
	}
	if charEnd, ok := p.runesEnd(length); ok && p.endsValue(charEnd) {
		return charEnd, true
	}
	return 0, false
}

// endsValue reports whether the text from i up to the next '<' or the end
// of input is blank or, after any blanks, a "//" comment.
func (p *parser) endsValue(i int) bool {
	after := bytes.TrimLeft(p.textAfter(i), " \t\r\n")
	return len(after) == 0 || bytes.HasPrefix(after, []byte("//"))
}

// runesEnd returns where n valid UTF-8 characters starting at p.pos end, and
// false if the input ends first or holds an invalid sequence on the way.
func (p *parser) runesEnd(n int) (int, bool) {
	i := p.pos
	for range n {
		if i >= len(p.data) {
			return 0, false
		}
		r, size := utf8.DecodeRune(p.data[i:])
		if r == utf8.RuneError && size <= 1 {
			return 0, false
		}
		i += size
	}
	return i, true
}

// textAfter returns the text from i up to the next '<' or the end of input.
func (p *parser) textAfter(i int) []byte {
	rest := p.data[i:]
	if j := bytes.IndexByte(rest, '<'); j >= 0 {
		return rest[:j]
	}
	return rest
}

// splitsRune reports whether ending a value at data[end] cuts a valid
// multi-byte UTF-8 character in two.
func splitsRune(data []byte, end int) bool {
	// A UTF-8 character is at most utf8.UTFMax bytes, so its first byte is
	// at most utf8.UTFMax-1 bytes before end.
	for start := end - 1; start >= max(0, end-utf8.UTFMax+1); start-- {
		if !utf8.RuneStart(data[start]) {
			continue
		}
		r, size := utf8.DecodeRune(data[start:])
		return r != utf8.RuneError && start+size > end
	}
	return false
}

// isASCII reports whether b holds only ASCII bytes.
func isASCII(b []byte) bool {
	for _, c := range b {
		if c >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

// marker handles a tag without a length: <EOH> or <EOR>.
func (p *parser) marker(name string) error {
	switch {
	case name == "EOH" && p.inHeader:
		p.file.Header.Fields = p.cur
		p.cur = nil
		p.inHeader = false
	case name == "EOR" && !p.inHeader:
		p.file.Records = append(p.file.Records, p.cur)
		p.cur = nil
	case name == "EOR":
		// An <EOR> in the header means the file's preamble ran straight
		// into records without the <EOH> that ends a header.
		return p.fail("", ErrMissingEOH)
	case name == "EOH":
		return p.fail("", fmt.Errorf("unexpected <%s>", name))
	default:
		return p.fail(name, errors.New("data specifier has no length"))
	}
	return nil
}

// utf8BOM is the byte order mark some programs write at the start of a file.
var utf8BOM = []byte("\xef\xbb\xbf")

// hasEOH reports whether data contains an <EOH> tag in any case.
func hasEOH(data []byte) bool {
	return bytes.Contains(bytes.ToUpper(data), []byte("<EOH>"))
}
