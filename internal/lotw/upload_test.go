package lotw

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const acceptedBody = `<html><body>
<!-- .UPL.  accepted -->
<!-- .UPLMESSAGE. File queued for processing -->
</body></html>`

const rejectedBody = `<html><body>
<!-- .UPL.  rejected -->
<!-- .UPLMESSAGE. Signature verification failed -->
</body></html>`

func TestUploadAccepted(t *testing.T) {
	payload := []byte{0x1f, 0x8b, 0x08, 0x00, 1, 2, 3}
	var gotFile []byte
	var gotName, gotType, gotUA, gotMethod string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotUA = r.UserAgent()
		f, hdr, err := r.FormFile("upfile")
		if !assert.NoError(t, err) {
			return
		}
		defer func() { assert.NoError(t, f.Close()) }()
		gotName = hdr.Filename
		gotType = hdr.Header.Get("Content-Type")
		gotFile, err = io.ReadAll(f)
		assert.NoError(t, err)
		_, _ = io.WriteString(w, acceptedBody)
	}))
	defer srv.Close()

	u := Uploader{
		URL:       srv.URL,
		Client:    srv.Client(),
		UserAgent: "jstlogger/1.2.3",
		Now:       func() time.Time { return time.Date(2026, 11, 28, 14, 5, 9, 0, time.FixedZone("x", 3600)) },
	}
	require.NoError(t, u.Upload(t.Context(), "W1AW/4", payload))
	assert.Equal(t, http.MethodPost, gotMethod)
	assert.Equal(t, payload, gotFile)
	assert.Equal(t, "w1aw-4-20261128-130509-jstlogger.tq8", gotName)
	assert.Equal(t, "application/octet-stream", gotType)
	assert.Equal(t, "jstlogger/1.2.3", gotUA)
}

func TestUploadFailures(t *testing.T) {
	tests := []struct {
		name    string
		status  int
		body    string
		wantErr error
		wantMsg string
	}{
		{"rejected", http.StatusOK, rejectedBody, ErrUploadRejected, "Signature verification failed"},
		{"no marker", http.StatusOK, "<html><body><p>Something odd happened</p></body></html>", ErrUploadRejected, "Something odd happened"},
		{"server error", http.StatusInternalServerError, "oops", nil, "500"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = io.WriteString(w, tt.body)
			}))
			defer srv.Close()
			err := Uploader{URL: srv.URL, Client: srv.Client()}.Upload(t.Context(), "W1AW", []byte("x"))
			require.Error(t, err)
			if tt.wantErr != nil {
				require.ErrorIs(t, err, tt.wantErr)
			} else {
				assert.NotErrorIs(t, err, ErrUploadRejected)
			}
			assert.Contains(t, err.Error(), tt.wantMsg)
		})
	}
}

func TestUploadNetworkError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	addr := srv.URL
	srv.Close()
	err := Uploader{URL: addr}.Upload(t.Context(), "W1AW", []byte("x"))
	require.Error(t, err)
	var ue *url.Error
	require.ErrorAs(t, err, &ue)
	assert.NotErrorIs(t, err, ErrUploadRejected)
}

func TestUploadCanceled(t *testing.T) {
	release := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { <-release }))
	defer srv.Close()
	defer close(release)
	ctx, cancel := context.WithCancel(t.Context())
	go func() {
		time.Sleep(50 * time.Millisecond)
		cancel()
	}()
	err := Uploader{URL: srv.URL, Client: srv.Client()}.Upload(ctx, "W1AW", []byte("x"))
	require.Error(t, err)
	assert.True(t, errors.Is(err, context.Canceled), "got %v", err)
}

func TestUploadFileName(t *testing.T) {
	at := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	assert.Equal(t, "w1aw-20260102-030405-jstlogger.tq8", uploadFileName("W1AW", at))
	assert.Equal(t, "vp2e-w1aw-p-20260102-030405-jstlogger.tq8", uploadFileName("VP2E/W1AW/P", at))
}

func TestUploadRefusesRedirects(t *testing.T) {
	for _, tt := range redirectClients {
		t.Run(tt.name, func(t *testing.T) {
			addr, hits := redirectServers(t)

			err := Uploader{URL: addr, Client: tt.client}.Upload(t.Context(), "W1AW", []byte{1, 2, 3})

			require.ErrorIs(t, err, ErrRedirect)
			assert.Zero(t, hits.Load(), "the redirect is not followed")
		})
	}
}
