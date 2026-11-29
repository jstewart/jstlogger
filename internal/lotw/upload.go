package lotw

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// DefaultUploadURL is where LoTW accepts signed TQ8 files.
const DefaultUploadURL = "https://lotw.arrl.org/lotw/upload"

// defaultUploadTimeout bounds an upload made with the default client.
const defaultUploadTimeout = 2 * time.Minute

// maxResponseBytes caps how much of an upload response is read.
const maxResponseBytes = 1 << 20

// ErrUploadRejected reports a TQ8 file that LoTW did not accept. The error
// that wraps it carries the reason LoTW gave.
var ErrUploadRejected = errors.New("rejected")

// Markers that LoTW puts in its upload response page.
var (
	acceptedRE = regexp.MustCompile(`<!-- \.UPL\.\s*accepted -->`)
	messageRE  = regexp.MustCompile(`(?s)<!-- \.UPLMESSAGE\.\s*(.*?)\s*-->`)
	tagRE      = regexp.MustCompile(`(?s)<[^>]*>`)
	spaceRE    = regexp.MustCompile(`\s+`)
)

// Uploader sends signed TQ8 files to LoTW.
type Uploader struct {
	// URL is the upload address; empty means DefaultUploadURL.
	URL string
	// Client makes the request. Nil means a client with a two-minute
	// timeout that refuses redirects. A client given here is used as it
	// is.
	Client *http.Client
	// UserAgent is sent with the request, such as "jstlogger/1.2.3";
	// empty means "jstlogger".
	UserAgent string
	// Now returns the current time, used to name the file; nil means
	// time.Now.
	Now func() time.Time
}

// Upload posts a gzipped TQ8 file signed for callsign. It returns nil only
// when LoTW reports the file accepted. LoTW processes accepted files
// later, so acceptance does not mean the QSOs are in LoTW yet. A response
// without the accepted marker returns an error wrapping ErrUploadRejected.
// A network failure returns an error wrapping the *url.Error.
func (u Uploader) Upload(ctx context.Context, callsign string, tq8 []byte) error {
	if err := u.upload(ctx, callsign, tq8); err != nil {
		return fmt.Errorf("lotw: upload: %w", err)
	}
	return nil
}

// upload does the work of Upload, returning unprefixed errors.
func (u Uploader) upload(ctx context.Context, callsign string, tq8 []byte) error {
	now := time.Now
	if u.Now != nil {
		now = u.Now
	}
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("upfile", uploadFileName(callsign, now()))
	if err != nil {
		return err
	}
	if _, err := part.Write(tq8); err != nil {
		return err
	}
	if err := mw.Close(); err != nil {
		return err
	}

	target := u.URL
	if target == "" {
		target = DefaultUploadURL
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target, &body)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	req.Header.Set("User-Agent", userAgent(u.UserAgent))

	client := u.Client
	if client == nil {
		client = &http.Client{Timeout: defaultUploadTimeout, CheckRedirect: refuseRedirect}
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	page, err := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if err != nil {
		return fmt.Errorf("read response: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	if acceptedRE.Match(page) {
		return nil
	}
	return fmt.Errorf("%w: %s", ErrUploadRejected, rejectionReason(page))
}

// userAgent returns ua, or "jstlogger" when it is empty.
func userAgent(ua string) string {
	if ua == "" {
		return "jstlogger"
	}
	return ua
}

// rejectionReason returns a short excerpt of an upload response: the LoTW
// message when there is one, otherwise the start of the page text.
func rejectionReason(page []byte) string {
	var text string
	if m := messageRE.FindSubmatch(page); m != nil {
		text = string(m[1])
	} else {
		text = tagRE.ReplaceAllString(string(page), " ")
	}
	text = strings.TrimSpace(spaceRE.ReplaceAllString(text, " "))
	if text == "" {
		return "no reason given"
	}
	const maxLen = 200
	if len(text) > maxLen {
		cut := maxLen
		for cut > 0 && !utf8.RuneStart(text[cut]) {
			cut--
		}
		text = text[:cut] + "..."
	}
	return text
}

// uploadFileName names an uploaded file after the callsign and time, as
// in "w1aw-20261128-130509-jstlogger.tq8".
func uploadFileName(callsign string, at time.Time) string {
	call := []byte(strings.ToLower(callsign))
	for i, b := range call {
		if (b < 'a' || b > 'z') && (b < '0' || b > '9') {
			call[i] = '-'
		}
	}
	return fmt.Sprintf("%s-%s-jstlogger.tq8", call, at.UTC().Format("20060102-150405"))
}
