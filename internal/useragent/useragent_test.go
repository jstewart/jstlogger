package useragent_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/useragent"
)

func TestString(t *testing.T) {
	assert.Equal(t, "jstlogger/1.2.3", useragent.String("1.2.3"))
	assert.Equal(t, "jstlogger/dev", useragent.String("dev"))
}

// get sends a GET request to a test server through rt with the given
// User-Agent, unset when it is empty, and returns the User-Agent the server
// saw.
func get(t *testing.T, rt http.RoundTripper, ua string) string {
	t.Helper()
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("User-Agent")
	}))
	t.Cleanup(srv.Close)
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL, nil)
	require.NoError(t, err)
	if ua != "" {
		req.Header.Set("User-Agent", ua)
	}
	resp, err := (&http.Client{Transport: rt}).Do(req)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())
	return got
}

func TestTransportSetsUserAgent(t *testing.T) {
	rt := &useragent.Transport{Agent: "jstlogger/1.2.3"}
	assert.Equal(t, "jstlogger/1.2.3", get(t, rt, ""))
}

func TestTransportKeepsRequestUserAgent(t *testing.T) {
	rt := &useragent.Transport{Agent: "jstlogger/1.2.3"}
	assert.Equal(t, "other/9", get(t, rt, "other/9"))
}

// recorder is a RoundTripper that records the request it is given.
type recorder struct{ req *http.Request }

func (r *recorder) RoundTrip(req *http.Request) (*http.Response, error) {
	r.req = req
	return nil, errors.New("recorded")
}

func TestTransportLeavesRequestUntouched(t *testing.T) {
	base := &recorder{}
	rt := &useragent.Transport{Agent: "jstlogger/1.2.3", Base: base}
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://example.invalid/", nil)
	require.NoError(t, err)

	_, err = rt.RoundTrip(req)
	require.Error(t, err)

	assert.Empty(t, req.Header.Get("User-Agent"), "caller's request was modified")
	require.NotNil(t, base.req)
	assert.Equal(t, "jstlogger/1.2.3", base.req.Header.Get("User-Agent"))
}
