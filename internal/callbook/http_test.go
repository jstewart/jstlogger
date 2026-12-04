package callbook

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// redirectServers starts a server that redirects every request to a second
// server, echoing the original query string in the Location. It returns the
// first server and a counter of the requests the second one received.
func redirectServers(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(target.Close)
	src := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/?"+r.URL.RawQuery, http.StatusFound)
	}))
	t.Cleanup(src.Close)
	return src, &hits
}

// sessionThenDrop starts a server that answers a login request (one whose
// query has loginParam) with reply, then drops the connection on every other
// request so that it fails in transport.
func sessionThenDrop(t *testing.T, loginParam, reply string) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Has(loginParam) {
			_, _ = w.Write([]byte(reply))
			return
		}
		hj, ok := w.(http.Hijacker)
		if !ok {
			http.Error(w, "cannot hijack", http.StatusInternalServerError)
			return
		}
		conn, _, err := hj.Hijack()
		if err != nil {
			return
		}
		_ = conn.Close()
	}))
	t.Cleanup(srv.Close)
	return srv
}

// assertNoSecrets fails t if msg holds any of secrets.
func assertNoSecrets(t *testing.T, msg string, secrets ...string) {
	t.Helper()
	for _, s := range secrets {
		assert.NotContains(t, msg, s)
	}
}

func TestLookupRefusesRedirect(t *testing.T) {
	lookups := []struct {
		name   string
		param  string
		lookup func(t *testing.T, srv *httptest.Server, client *http.Client) error
	}{
		{
			name:  ServiceQRZ,
			param: "password=",
			lookup: func(t *testing.T, srv *httptest.Server, client *http.Client) error {
				q := &QRZ{Username: "N0CALL", Password: testPassword, Client: client, URL: srv.URL}
				_, err := q.Lookup(t.Context(), "W1AW")
				return err
			},
		},
		{
			name:  ServiceHamQTH,
			param: "p=",
			lookup: func(t *testing.T, srv *httptest.Server, client *http.Client) error {
				h := &HamQTH{Username: "n0call", Password: testPassword, Client: client, URL: srv.URL}
				_, err := h.Lookup(t.Context(), "OK1RR")
				return err
			},
		},
	}
	clients := []struct {
		name   string
		client func(srv *httptest.Server) *http.Client
	}{
		{"server client", func(srv *httptest.Server) *http.Client { return srv.Client() }},
		{"default client", func(*httptest.Server) *http.Client { return nil }},
	}
	for _, lk := range lookups {
		for _, cl := range clients {
			t.Run(fmt.Sprintf("%s/%s", lk.name, cl.name), func(t *testing.T) {
				src, hits := redirectServers(t)
				err := lk.lookup(t, src, cl.client(src))
				require.ErrorIs(t, err, ErrRedirect)
				var ne *NetworkError
				require.ErrorAs(t, err, &ne)
				assert.Equal(t, lk.name, ne.Service)
				assert.Zero(t, hits.Load(), "redirect target received a request")
				assertNoSecrets(t, err.Error(), testPassword, url.QueryEscape(testPassword), "s3cr", lk.param)
			})
		}
	}
}

func TestQRZLookupSessionKeyNotInTransportError(t *testing.T) {
	const key = "sk-SECRETKEY"
	reply := `<?xml version="1.0" encoding="utf-8" ?>
<QRZDatabase version="1.34" xmlns="http://xmldata.qrz.com">
  <Session><Key>` + key + `</Key></Session>
</QRZDatabase>`
	srv := sessionThenDrop(t, "username", reply)

	q := &QRZ{Username: "N0CALL", Password: testPassword, Client: srv.Client(), URL: srv.URL}
	_, err := q.Lookup(t.Context(), "W1AW")
	var ne *NetworkError
	require.ErrorAs(t, err, &ne)
	assertNoSecrets(t, err.Error(), key, "SECRETKEY", "s=", testPassword, "password=")
}

func TestHamQTHLookupSessionIDNotInTransportError(t *testing.T) {
	const id = "sid-SECRETSESSION"
	reply := `<?xml version="1.0"?>
<HamQTH version="2.8" xmlns="https://www.hamqth.com">
  <session><session_id>` + id + `</session_id></session>
</HamQTH>`
	srv := sessionThenDrop(t, "u", reply)

	h := &HamQTH{Username: "n0call", Password: testPassword, Client: srv.Client(), URL: srv.URL}
	_, err := h.Lookup(t.Context(), "OK1RR")
	var ne *NetworkError
	require.ErrorAs(t, err, &ne)
	assertNoSecrets(t, err.Error(), id, "SECRETSESSION", "id=", testPassword, "p=")
}

func TestNoRedirects(t *testing.T) {
	t.Run("nil client", func(t *testing.T) {
		c := noRedirects(nil)
		require.NotNil(t, c)
		assert.ErrorIs(t, c.CheckRedirect(nil, nil), ErrRedirect)
		assert.Nil(t, http.DefaultClient.CheckRedirect, "http.DefaultClient is untouched")
	})
	t.Run("caller client", func(t *testing.T) {
		follow := func(*http.Request, []*http.Request) error { return nil }
		given := &http.Client{CheckRedirect: follow}
		c := noRedirects(given)
		assert.NotSame(t, given, c)
		assert.ErrorIs(t, c.CheckRedirect(nil, nil), ErrRedirect)
		assert.NoError(t, given.CheckRedirect(nil, nil), "the caller's client is untouched")
	})
}
