// Package useragent names jstlogger in the User-Agent header of outgoing
// HTTP requests, so that services can tell its traffic apart from other
// clients'. The header carries only the program name and version, nothing
// that identifies the user.
package useragent

import "net/http"

// String returns jstlogger's User-Agent for the given build version, such
// as "jstlogger/1.2.3".
func String(version string) string {
	return "jstlogger/" + version
}

// Transport is an http.RoundTripper that sets the User-Agent header of each
// request lacking one to Agent, then sends it through Base. A request that
// already has a User-Agent is sent unchanged.
type Transport struct {
	// Agent is the User-Agent to set, such as String(version).
	Agent string
	// Base sends the requests; nil means http.DefaultTransport.
	Base http.RoundTripper
}

// RoundTrip implements http.RoundTripper. It leaves req itself untouched,
// as the RoundTripper contract requires, and sets the header on a copy.
func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	if req.Header.Get("User-Agent") != "" {
		return base.RoundTrip(req)
	}
	r := req.Clone(req.Context())
	r.Header.Set("User-Agent", t.Agent)
	return base.RoundTrip(r)
}
