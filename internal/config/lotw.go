package config

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jstewart/jstlogger/internal/homepath"
)

// Configured reports whether l is set up for syncing with LoTW, which
// takes a username or at least one certificate.
func (l LoTW) Configured() bool {
	return l.Username != "" || len(l.Certificates) > 0
}

// CertificatePaths returns l.Certificates with each callsign trimmed and
// upper-cased, and a leading "~/" in each path, or "~\" on Windows,
// replaced with $HOME (or %USERPROFILE% when HOME is unset), read through
// getenv. A bare "~" is the home directory itself. Other paths are returned
// unchanged. It returns an error naming the path when a path starts with ~
// and neither is set.
func (l LoTW) CertificatePaths(getenv func(string) string) (map[string]string, error) {
	home := func() (string, error) {
		if dir := homeDir(getenv); dir != "" {
			return dir, nil
		}
		return "", errors.New("neither $HOME nor %USERPROFILE% is set")
	}
	paths := make(map[string]string, len(l.Certificates))
	for call, path := range l.Certificates {
		expanded, err := homepath.Expand(path, home)
		if err != nil {
			return nil, fmt.Errorf("lotw certificate for %s: %w", normalizeCallsign(call), err)
		}
		paths[normalizeCallsign(call)] = expanded
	}
	return paths, nil
}

// normalizeCallsign returns call trimmed and upper-cased.
func normalizeCallsign(call string) string {
	return strings.ToUpper(strings.TrimSpace(call))
}

// validCallsign reports whether call looks like a callsign: letters and
// digits, with at least one of each, in parts separated by single slashes,
// such as "W1AW" or "VP2E/W1AW". It does not check the call is issued.
func validCallsign(call string) bool {
	var letter, digit bool
	for part := range strings.SplitSeq(call, "/") {
		if part == "" {
			return false
		}
		for _, r := range part {
			switch {
			case r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z':
				letter = true
			case r >= '0' && r <= '9':
				digit = true
			default:
				return false
			}
		}
	}
	return letter && digit
}
