package config

import (
	"bytes"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// writeTOML runs WriteTOML on c and returns the output.
func writeTOML(t *testing.T, c Config) string {
	t.Helper()
	var buf bytes.Buffer
	require.NoError(t, WriteTOML(&buf, c))
	return buf.String()
}

func TestWriteTOMLRoundTrip(t *testing.T) {
	tests := []struct {
		name   string
		config func(t *testing.T) Config
	}{
		{name: "full example", config: fullConfig},
		{name: "default template", config: func(t *testing.T) Config {
			c, _ := load(t, string(DefaultTemplate))
			return c
		}},
		{name: "logbook path and unit set", config: func(t *testing.T) Config {
			c := fullConfig(t)
			c.Logbook = Logbook{Path: "/data/log.db", DistanceUnit: DistanceUnitMi}
			return c
		}},
		{name: "background set", config: func(t *testing.T) Config {
			c := fullConfig(t)
			c.UI = UI{Background: BackgroundLight}
			return c
		}},
		{name: "custom index format with significant spacing", config: func(t *testing.T) Config {
			c := fullConfig(t)
			c.Index = Index{Format: "  %-10c  %-*C 'x' ", PagerIndexLines: DefaultPagerIndexLines, Sort: DefaultIndexSort}
			return c
		}},
		{name: "custom pager_index_lines", config: func(t *testing.T) Config {
			c := fullConfig(t)
			c.Index.PagerIndexLines = 3
			return c
		}},
		{name: "callbook without passwords", config: func(t *testing.T) Config {
			c := fullConfig(t)
			c.Callbook = Callbook{
				Services: []string{CallbookQRZ},
				CacheTTL: 0,
				QRZ:      QRZAccount{Username: "W1AW", FullName: true},
				HamQTH:   CallbookAccount{Username: "w1aw"},
			}
			return c
		}},
		{name: "lotw without a password", config: func(t *testing.T) Config {
			c := fullConfig(t)
			c.LoTW = LoTW{Username: "W1AW", Certificates: map[string]string{
				"W1AW":   "~/.config/jstlogger/lotw/W1AW.p12",
				"W1AW/4": "/path/to/W1AW-4.p12",
			}}
			return c
		}},
		{name: "station county", config: func(t *testing.T) Config {
			c := fullConfig(t)
			st := c.Stations["portable"]
			st.County = "Deschutes"
			c.Stations["portable"] = st
			return c
		}},
		{name: "listeners", config: func(t *testing.T) Config {
			c := fullConfig(t)
			c.Listeners = map[string]Listener{
				"wsjtx": {Protocol: ProtocolWSJTX, Address: "224.0.0.1:2237", Interface: "lo0", Tags: []string{"wsjtx"}},
				"local": {Protocol: ProtocolWSJTX, Address: DefaultListenerAddress},
				"jtdx": {Protocol: ProtocolWSJTX, Address: "127.0.0.1:2238", Highlight: true, Colors: HighlightColors{
					New:            HighlightColor{Background: "#00ff00"},
					Worked:         DefaultHighlightColors.Worked,
					WorkedBandMode: HighlightColor{},
					NewEntity:      DefaultHighlightColors.NewEntity,
					NewEntityBand:  HighlightColor{Foreground: "#000000"},
				}},
			}
			return c
		}},
		{name: "session effective config", config: func(t *testing.T) Config {
			return resolve(t, Overrides{Station: "portable", Grid: "FN31", POTA: []string{"US-0001"}, NoRig: true}).Config
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := tt.config(t)
			got, res := load(t, writeTOML(t, want))
			assert.Empty(t, res.Warnings)
			assert.Equal(t, want, got)
			assert.Equal(t, want.Validate("") == nil, got.Validate("") == nil)
		})
	}
}

func TestWriteTOMLValidConfigStaysValid(t *testing.T) {
	c := fullConfig(t)
	got, _ := load(t, writeTOML(t, c))
	assert.NoError(t, got.Validate(""))
}

func TestWriteTOMLPollIntervalIsDuration(t *testing.T) {
	tests := []struct {
		d    time.Duration
		want string
	}{
		{d: time.Second, want: `poll_interval = '1s'`},
		{d: 500 * time.Millisecond, want: `poll_interval = '500ms'`},
	}
	for _, tt := range tests {
		t.Run(tt.d.String(), func(t *testing.T) {
			c := fullConfig(t)
			c.Rig.PollInterval = tt.d
			assert.Contains(t, writeTOML(t, c), tt.want)
		})
	}
}

func TestWriteTOMLOmitsNilSpawn(t *testing.T) {
	c := fullConfig(t)
	out := writeTOML(t, c)
	assert.Contains(t, out, "[rig.profiles.ic7300.spawn]")
	assert.NotContains(t, out, "[rig.profiles.portable.spawn]")
}

func TestWriteTOMLLogbook(t *testing.T) {
	tests := []struct {
		name    string
		logbook Logbook
		want    []string
		notWant []string
	}{
		{
			name:    "empty path is omitted",
			logbook: Logbook{DistanceUnit: DistanceUnitKm},
			want:    []string{"[logbook]", "distance_unit = 'km'"},
			notWant: []string{"path ="},
		},
		{
			name:    "path is written when set",
			logbook: Logbook{Path: "/data/log.db", DistanceUnit: DistanceUnitMi},
			want:    []string{"[logbook]", "path = '/data/log.db'", "distance_unit = 'mi'"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := fullConfig(t)
			c.Logbook = tt.logbook
			out := writeTOML(t, c)
			for _, w := range tt.want {
				assert.Contains(t, out, w)
			}
			for _, w := range tt.notWant {
				assert.NotContains(t, out, w)
			}
		})
	}
}

func TestWriteTOMLCallbook(t *testing.T) {
	tests := []struct {
		name     string
		callbook Callbook
		want     []string
		notWant  []string
	}{
		{
			name: "passwords are masked",
			callbook: Callbook{
				Services: []string{CallbookQRZ, CallbookHamQTH},
				CacheTTL: 24 * time.Hour,
				QRZ:      QRZAccount{Username: "W1AW", Password: "qrz-secret", FullName: true},
				HamQTH:   CallbookAccount{Username: "w1aw", Password: "hamqth-secret"},
			},
			want: []string{
				"[callbook]", "services = ['qrz', 'hamqth']", "cache_ttl = '24h0m0s'",
				"[callbook.qrz]", "username = 'W1AW'", "full_name = true",
				"[callbook.hamqth]", "username = 'w1aw'",
				"password = '********'",
			},
			notWant: []string{"qrz-secret", "hamqth-secret"},
		},
		{
			name:     "empty passwords stay empty",
			callbook: Callbook{CacheTTL: DefaultCallbookCacheTTL},
			want:     []string{"cache_ttl = '168h0m0s'", "password = ''"},
			notWant:  []string{"********"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := fullConfig(t)
			c.Callbook = tt.callbook
			out := writeTOML(t, c)
			for _, w := range tt.want {
				assert.Contains(t, out, w)
			}
			for _, w := range tt.notWant {
				assert.NotContains(t, out, w)
			}
		})
	}
}

func TestWriteTOMLLoTW(t *testing.T) {
	tests := []struct {
		name    string
		lotw    LoTW
		want    []string
		notWant []string
	}{
		{
			name: "password is masked and certificates are a table",
			lotw: LoTW{
				Username:     "W1AW",
				Password:     "lotw-secret",
				Certificates: map[string]string{"W1AW": "/certs/W1AW.p12", "W1AW/4": "/certs/W1AW-4.p12"},
			},
			want: []string{
				"[lotw]", "username = 'W1AW'", "password = '********'",
				"[lotw.certificates]", "W1AW = '/certs/W1AW.p12'", "'W1AW/4' = '/certs/W1AW-4.p12'",
			},
			notWant: []string{"lotw-secret"},
		},
		{
			name:    "no certificates omits the table",
			lotw:    LoTW{},
			want:    []string{"[lotw]"},
			notWant: []string{"[lotw.certificates]"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := fullConfig(t)
			c.Callbook = Callbook{CacheTTL: DefaultCallbookCacheTTL}
			c.LoTW = tt.lotw
			out := writeTOML(t, c)
			for _, w := range tt.want {
				assert.Contains(t, out, w)
			}
			for _, w := range tt.notWant {
				assert.NotContains(t, out, w)
			}
		})
	}
}

func TestWriteTOMLStationCounty(t *testing.T) {
	out := writeTOML(t, fullConfig(t))
	assert.Contains(t, out, "county = 'Alameda'")
}

func TestWriteTOMLListeners(t *testing.T) {
	tests := []struct {
		name      string
		listeners map[string]Listener
		want      []string
		notWant   []string
	}{
		{
			name:    "no listeners are omitted",
			notWant: []string{"listeners"},
		},
		{
			name: "unset interface and tags are omitted",
			listeners: map[string]Listener{
				"local": {Protocol: ProtocolWSJTX, Address: DefaultListenerAddress},
			},
			want:    []string{"[listeners.local]", "protocol = 'wsjtx'", "address = '127.0.0.1:2237'"},
			notWant: []string{"interface =", "tags =", "highlight =", "colors"},
		},
		{
			name: "interface and tags are written when set",
			listeners: map[string]Listener{
				"wsjtx": {Protocol: ProtocolWSJTX, Address: "224.0.0.1:2237", Interface: "lo0", Tags: []string{"wsjtx"}},
			},
			want: []string{"[listeners.wsjtx]", "interface = 'lo0'", "tags = ['wsjtx']"},
		},
		{
			name: "highlight and its colors are written when set",
			listeners: map[string]Listener{
				"wsjtx": {Protocol: ProtocolWSJTX, Address: DefaultListenerAddress, Highlight: true, Colors: DefaultHighlightColors},
			},
			want: []string{"highlight = true", "[listeners.wsjtx.colors.worked]", "[listeners.wsjtx.colors.worked_band_mode]"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := fullConfig(t)
			c.Listeners = tt.listeners
			out := writeTOML(t, c)
			for _, w := range tt.want {
				assert.Contains(t, out, w)
			}
			for _, w := range tt.notWant {
				assert.NotContains(t, out, w)
			}
		})
	}
}

// failWriter fails every write.
type failWriter struct{}

var errWrite = errors.New("write failed")

func (failWriter) Write([]byte) (int, error) { return 0, errWrite }

func TestWriteTOMLWriteError(t *testing.T) {
	err := WriteTOML(failWriter{}, fullConfig(t))
	require.Error(t, err)
	assert.ErrorIs(t, err, errWrite)
}
