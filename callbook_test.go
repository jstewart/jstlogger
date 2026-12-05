package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/jstewart/jstlogger/internal/callbook"
	"github.com/jstewart/jstlogger/internal/config"
	"github.com/jstewart/jstlogger/internal/useragent"
)

func TestNewCallbookWithoutServices(t *testing.T) {
	assert.Nil(t, newCallbook(config.Callbook{CacheTTL: time.Hour}, newTransport()))
}

func TestNewCallbook(t *testing.T) {
	cfg := config.Callbook{
		Services: []string{config.CallbookHamQTH, config.CallbookQRZ},
		CacheTTL: 2 * time.Hour,
		QRZ:      config.QRZAccount{Username: "w1aw", Password: "qrz-pw", FullName: true},
		HamQTH:   config.CallbookAccount{Username: "ve3abc", Password: "hamqth-pw"},
	}

	l := newCallbook(cfg, newTransport())

	cache, ok := l.(*callbook.Cache)
	require.True(t, ok, "lookup is %T, want *callbook.Cache", l)
	assert.Equal(t, 2*time.Hour, cache.TTL)
	chain, ok := cache.Next.(callbook.Chain)
	require.True(t, ok, "cache wraps %T, want callbook.Chain", cache.Next)
	require.Len(t, chain, 2)

	hamqth, ok := chain[0].(*callbook.HamQTH)
	require.True(t, ok, "first service is %T, want *callbook.HamQTH", chain[0])
	assert.Equal(t, "ve3abc", hamqth.Username)
	assert.Equal(t, "hamqth-pw", hamqth.Password)
	require.NotNil(t, hamqth.Client)
	assert.Equal(t, callbookTimeout, hamqth.Client.Timeout)

	qrz, ok := chain[1].(*callbook.QRZ)
	require.True(t, ok, "second service is %T, want *callbook.QRZ", chain[1])
	assert.Equal(t, "w1aw", qrz.Username)
	assert.Equal(t, "qrz-pw", qrz.Password)
	assert.True(t, qrz.FullName)
	require.NotNil(t, qrz.Client)
	assert.Equal(t, callbookTimeout, qrz.Client.Timeout)
}

func TestNewCallbookNamesJstlogger(t *testing.T) {
	var agents []string
	srv := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		agents = append(agents, r.UserAgent())
	}))
	t.Cleanup(srv.Close)
	cfg := config.Callbook{
		Services: []string{config.CallbookHamQTH, config.CallbookQRZ},
		CacheTTL: time.Hour,
	}
	chain := newCallbook(cfg, newTransport()).(*callbook.Cache).Next.(callbook.Chain)
	clients := []*http.Client{chain[0].(*callbook.HamQTH).Client, chain[1].(*callbook.QRZ).Client}

	for _, c := range clients {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, srv.URL, nil)
		require.NoError(t, err)
		resp, err := c.Do(req)
		require.NoError(t, err)
		require.NoError(t, resp.Body.Close())
	}

	want := useragent.String(version)
	assert.Equal(t, []string{want, want}, agents)
}
