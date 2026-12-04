package callbook

import (
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

// maxReplyBytes caps the size of a callbook reply.
const maxReplyBytes = 1 << 20

// getXML sends a GET request for endpoint with the query params and decodes
// the XML reply into out. A failure to reach service, a status other than
// 200 OK, or an unparseable reply is a *NetworkError. No error it returns
// holds the request URL, which may carry a password or session key.
//
// client should come from noRedirects, so that a redirect, which could
// resend the credentials in the query to another host, is a *NetworkError
// wrapping ErrRedirect rather than followed.
func getXML(ctx context.Context, client *http.Client, endpoint, service string, params url.Values, out any) (err error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return fmt.Errorf("callbook: %s: parse URL: %w", service, err)
	}
	u.RawQuery = params.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return fmt.Errorf("callbook: %s: build request: %w", service, redact(err))
	}
	resp, err := client.Do(req)
	if err != nil {
		return &NetworkError{Service: service, Err: redact(err)}
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil {
			err = errors.Join(err, fmt.Errorf("callbook: %s: close body: %w", service, cerr))
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return &NetworkError{Service: service, Err: fmt.Errorf("unexpected status %s", resp.Status)}
	}
	if err := xml.NewDecoder(io.LimitReader(resp.Body, maxReplyBytes)).Decode(out); err != nil {
		return &NetworkError{Service: service, Err: fmt.Errorf("parse reply: %w", err)}
	}
	return nil
}

// noRedirects returns a copy of c, or of http.DefaultClient when c is nil,
// that refuses every redirect, since a callbook request URL holds
// credentials. The copy shares c's Transport, so connections are still
// pooled, and c itself is left untouched.
func noRedirects(c *http.Client) *http.Client {
	if c == nil {
		c = http.DefaultClient
	}
	cp := *c
	cp.CheckRedirect = refuseRedirect
	return &cp
}

// refuseRedirect is the CheckRedirect function of every callbook request.
func refuseRedirect(*http.Request, []*http.Request) error {
	return ErrRedirect
}

// redact strips the request URL from a *url.Error, keeping its operation
// and cause.
func redact(err error) error {
	if ue, ok := errors.AsType[*url.Error](err); ok {
		return fmt.Errorf("%s request: %w", ue.Op, ue.Err)
	}
	return err
}
