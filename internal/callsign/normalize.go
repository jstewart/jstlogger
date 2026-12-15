package callsign

import "strings"

// Normalize returns call as callsigns are compared and stored: without
// surrounding space, in upper case.
func Normalize(call string) string {
	return strings.ToUpper(strings.TrimSpace(call))
}

// IsLetter reports whether b is an ASCII letter, in either case, as
// callsigns and the state codes written with them use.
func IsLetter(b byte) bool {
	return ('A' <= b && b <= 'Z') || ('a' <= b && b <= 'z')
}
