package config

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// writeConfig writes content to config.toml in a fresh temp dir and returns
// its path.
func writeConfig(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "config.toml")
	require.NoError(t, os.WriteFile(p, []byte(content), 0o600))
	return p
}

// load runs Load on content as an explicit config file and requires success.
func load(t *testing.T, content string) (Config, LoadResult) {
	t.Helper()
	p := writeConfig(t, content)
	c, res, err := Load(p, true)
	require.NoError(t, err)
	return c, res
}

func TestLoadFirstRunCreatesTemplate(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "xdg", "jstlogger")
	p := filepath.Join(dir, "config.toml")

	c, res, err := Load(p, false)
	require.NoError(t, err)

	assert.True(t, res.Created)
	assert.Equal(t, p, res.Path)
	assert.Empty(t, res.Warnings)

	got, err := os.ReadFile(p)
	require.NoError(t, err)
	assert.Equal(t, DefaultTemplate, got)

	// The file may hold service passwords, so it and its directory are
	// private to the owner.
	if runtime.GOOS != "windows" {
		dirInfo, err := os.Stat(dir)
		require.NoError(t, err)
		assert.Equal(t, fs.FileMode(0o700), dirInfo.Mode().Perm())
		fileInfo, err := os.Stat(p)
		require.NoError(t, err)
		assert.Equal(t, fs.FileMode(0o600), fileInfo.Mode().Perm())
	}

	assert.Equal(t, DefaultStationName, c.DefaultStation)
	assert.Equal(t, map[string]Station{"home": {Name: "Home QTH"}}, c.Stations)
	assert.Equal(t, DefaultPollInterval, c.Rig.PollInterval)
}

func TestLoadExplicitMissingFile(t *testing.T) {
	p := filepath.Join(t.TempDir(), "missing.toml")

	_, _, err := Load(p, true)
	require.Error(t, err)
	assert.ErrorIs(t, err, fs.ErrNotExist)
	assert.Contains(t, err.Error(), p)

	_, statErr := os.Stat(p)
	assert.True(t, errors.Is(statErr, fs.ErrNotExist), "explicit path must not be created")
}

func TestLoadNeverOverwrites(t *testing.T) {
	const content = "# my config\ndefault_station = \"home\"\n\n[stations.home]\ncallsign = \"N0CALL\"\n"
	p := writeConfig(t, content)

	for _, explicit := range []bool{false, true} {
		_, res, err := Load(p, explicit)
		require.NoError(t, err)
		assert.False(t, res.Created)

		got, err := os.ReadFile(p)
		require.NoError(t, err)
		assert.Equal(t, content, string(got))
	}
}

func TestLoadDefaultsInCode(t *testing.T) {
	c, _ := load(t, "[stations.home]\ncallsign = \"N0CALL\"\n")

	assert.Equal(t, DefaultStationName, c.DefaultStation)
	assert.Equal(t, DefaultPollInterval, c.Rig.PollInterval)
	assert.Empty(t, c.Rig.Profile)
	assert.Empty(t, c.Rig.Profiles)
	assert.Equal(t, Logbook{DistanceUnit: DefaultDistanceUnit}, c.Logbook)
	assert.Equal(t, UI{Background: DefaultBackground}, c.UI)
	assert.Equal(t, Index{Format: DefaultIndexFormat, PagerIndexLines: DefaultPagerIndexLines, Sort: DefaultIndexSort}, c.Index)
}

func TestLoadIndex(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    Index
	}{
		{
			name:    "section absent uses the defaults",
			content: "",
			want:    Index{Format: DefaultIndexFormat, PagerIndexLines: DefaultPagerIndexLines, Sort: DefaultIndexSort},
		},
		{
			name:    "custom format is loaded verbatim",
			content: "[index]\nformat = \"  %-10c  %-*C \"\n",
			want:    Index{Format: "  %-10c  %-*C ", PagerIndexLines: DefaultPagerIndexLines, Sort: DefaultIndexSort},
		},
		{
			name:    "custom pager_index_lines",
			content: "[index]\npager_index_lines = 3\n",
			want:    Index{Format: DefaultIndexFormat, PagerIndexLines: 3, Sort: DefaultIndexSort},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, res := load(t, tt.content)
			assert.Empty(t, res.Warnings)
			assert.Equal(t, tt.want, c.Index)
		})
	}
}

func TestLoadLogbook(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    Logbook
	}{
		{
			name:    "section absent uses defaults",
			content: "",
			want:    Logbook{DistanceUnit: DistanceUnitMi},
		},
		{
			name:    "path and unit set",
			content: "[logbook]\npath = \"/data/log.db\"\ndistance_unit = \"km\"\n",
			want:    Logbook{Path: "/data/log.db", DistanceUnit: DistanceUnitKm},
		},
		{
			name:    "unit is lowercased and trimmed",
			content: "[logbook]\ndistance_unit = \" MI \"\n",
			want:    Logbook{DistanceUnit: DistanceUnitMi},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, res := load(t, tt.content)
			assert.Empty(t, res.Warnings)
			assert.Equal(t, tt.want, c.Logbook)
		})
	}
}

func TestLoadUI(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    UI
	}{
		{
			name:    "section absent detects the background",
			content: "",
			want:    UI{Background: BackgroundAuto},
		},
		{
			name:    "background set",
			content: "[ui]\nbackground = \"light\"\n",
			want:    UI{Background: BackgroundLight},
		},
		{
			name:    "background is lowercased and trimmed",
			content: "[ui]\nbackground = \" Dark \"\n",
			want:    UI{Background: BackgroundDark},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, res := load(t, tt.content)
			assert.Empty(t, res.Warnings)
			assert.Equal(t, tt.want, c.UI)
		})
	}
}

func TestLoadFileOverridesDefaults(t *testing.T) {
	c, _ := load(t, `
default_station = "portable"

[stations.portable]
callsign = "N0CALL/P"

[rig]
poll_interval = "500ms"
`)

	assert.Equal(t, "portable", c.DefaultStation)
	assert.Equal(t, 500*time.Millisecond, c.Rig.PollInterval)
}

func TestLoadIndexSort(t *testing.T) {
	tests := []struct {
		name         string
		content      string
		want         string
		wantWarnings []string
	}{
		{name: "unset uses the default", content: "", want: "reverse-date"},
		{name: "field", content: "[index]\nsort = \"band\"\n", want: "band"},
		{name: "reversed field", content: "[index]\nsort = \"reverse-call\"\n", want: "reverse-call"},
		{
			name:         "unknown falls back to the default with a warning",
			content:      "[index]\nsort = \"foo\"\n",
			want:         "reverse-date",
			wantWarnings: []string{`index.sort: unknown sort "foo"; using "reverse-date"`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, res := load(t, tt.content)
			assert.Equal(t, tt.wantWarnings, res.Warnings)
			assert.Equal(t, tt.want, c.Index.Sort)
		})
	}
}

func TestLoadUnknownKeyWarnings(t *testing.T) {
	_, res := load(t, `
colour = "red"

[stations.home]
callsign = "N0CALL"
colour   = "blue"

[rig]
bogus = 1

[rig.profiles.ic7300]
hots = "localhost"

  [rig.profiles.ic7300.spawn]
  modle = 3073
`)

	assert.Equal(t, []string{
		`unknown key "colour"`,
		`unknown key "rig.bogus"`,
		`unknown key "rig.profiles.ic7300.hots"`,
		`unknown key "rig.profiles.ic7300.spawn.modle"`,
		`unknown key "stations.home.colour"`,
	}, res.Warnings)
}

func TestLoadNoWarningsForKnownKeys(t *testing.T) {
	_, res := load(t, string(FullExample))
	assert.Empty(t, res.Warnings)
}

func TestLoadEmptyTables(t *testing.T) {
	c, res := load(t, `
[stations.home]

[rig.profiles.ic7300]

[rig.profiles.spawned]
  [rig.profiles.spawned.spawn]
`)

	assert.Empty(t, res.Warnings)
	assert.Equal(t, map[string]Station{"home": {Name: "home"}}, c.Stations)
	assert.Equal(t, map[string]RigProfile{
		"ic7300":  {Backend: BackendNone, Host: DefaultHost, Port: DefaultPort},
		"spawned": {Backend: BackendNone, Host: DefaultHost, Port: DefaultPort, Spawn: &Spawn{}},
	}, c.Rig.Profiles)
}

func TestLoadPerEntryDefaults(t *testing.T) {
	c, _ := load(t, `
[stations.home]
callsign = "N0CALL"

[stations.named]
name = "Named QTH"

[rig.profiles.backend_only]
backend = "rigctld"

[rig.profiles.explicit]
backend = "rigctld"
host    = ""
port    = 0
`)

	assert.Equal(t, "home", c.Stations["home"].Name, "name defaults to the table key")
	assert.Equal(t, "Named QTH", c.Stations["named"].Name)

	assert.Equal(t, RigProfile{Backend: BackendRigctld, Host: DefaultHost, Port: DefaultPort},
		c.Rig.Profiles["backend_only"])
	assert.Equal(t, RigProfile{Backend: BackendRigctld, Host: "", Port: 0},
		c.Rig.Profiles["explicit"], "explicitly set values are kept so validation can reject them")
}

func TestLoadLowercasesNamesAndReferences(t *testing.T) {
	c, _ := load(t, `
default_station = "HOME"

[stations.Home]
callsign    = "N0call"
rig_profile = "IC7300"

[rig]
profile = "Portable"

[rig.profiles.IC7300]
backend = "rigctld"
`)

	assert.Equal(t, "home", c.DefaultStation)
	assert.Equal(t, "portable", c.Rig.Profile)
	require.Contains(t, c.Stations, "home")
	assert.Equal(t, "ic7300", c.Stations["home"].RigProfile)
	assert.Equal(t, "N0call", c.Stations["home"].Callsign, "other values keep their case")
	assert.Contains(t, c.Rig.Profiles, "ic7300")
}

func TestLoadPollInterval(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    time.Duration
		wantErr []string
	}{
		{name: "seconds", value: `"2s"`, want: 2 * time.Second},
		{name: "milliseconds", value: `"250ms"`, want: 250 * time.Millisecond},
		{name: "zero parses (validation rejects it)", value: `"0s"`, want: 0},
		{name: "invalid string", value: `"fast"`, wantErr: []string{"rig.poll_interval", `"fast"`}},
		{name: "bare number", value: `5`, wantErr: []string{"rig.poll_interval", "5"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := writeConfig(t, "[rig]\npoll_interval = "+tt.value+"\n")
			c, _, err := Load(p, true)
			if tt.wantErr != nil {
				require.Error(t, err)
				for _, s := range tt.wantErr {
					assert.Contains(t, err.Error(), s)
				}
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, c.Rig.PollInterval)
		})
	}
}

func TestLoadPagerIndexLines(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    int
		wantErr []string
	}{
		{name: "whole number", value: `7`, want: 7},
		{name: "zero hides the strip", value: `0`, want: 0},
		{name: "negative loads (validation rejects it)", value: `-1`, want: -1},
		{name: "fraction", value: `2.5`, wantErr: []string{"index.pager_index_lines", "got 2.5"}},
		{name: "whole float", value: `10.0`, wantErr: []string{"index.pager_index_lines", "got 10"}},
		{name: "string", value: `"10"`, wantErr: []string{"index.pager_index_lines", "got 10"}},
		{name: "boolean", value: `true`, wantErr: []string{"index.pager_index_lines", "got true"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := writeConfig(t, "[index]\npager_index_lines = "+tt.value+"\n")
			c, _, err := Load(p, true)
			if tt.wantErr != nil {
				require.Error(t, err)
				for _, s := range tt.wantErr {
					assert.Contains(t, err.Error(), s)
				}
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, c.Index.PagerIndexLines)
		})
	}
}

func TestLoadInvalidTOML(t *testing.T) {
	p := writeConfig(t, "default_station = \n")
	_, _, err := Load(p, true)
	require.Error(t, err)
	assert.Contains(t, err.Error(), p)
}

func TestLoadCallbook(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    Callbook
		wantErr []string
	}{
		{
			name:    "defaults when the table is absent",
			content: "",
			want:    Callbook{CacheTTL: DefaultCallbookCacheTTL},
		},
		{
			name: "all keys",
			content: `[callbook]
services  = [" QRZ ", "HamQTH"]
cache_ttl = "24h"

[callbook.qrz]
username  = "W1AW"
password  = "secret"
full_name = true

[callbook.hamqth]
username = "w1aw"
password = "other"
`,
			want: Callbook{
				Services: []string{CallbookQRZ, CallbookHamQTH},
				CacheTTL: 24 * time.Hour,
				QRZ:      QRZAccount{Username: "W1AW", Password: "secret", FullName: true},
				HamQTH:   CallbookAccount{Username: "w1aw", Password: "other"},
			},
		},
		{
			name:    "zero cache_ttl keeps calls for the session only",
			content: "[callbook]\ncache_ttl = \"0\"\n",
			want:    Callbook{CacheTTL: 0},
		},
		{
			name:    "invalid cache_ttl",
			content: "[callbook]\ncache_ttl = \"forever\"\n",
			wantErr: []string{"callbook.cache_ttl", `"forever"`},
		},
		{
			name:    "bare number cache_ttl",
			content: "[callbook]\ncache_ttl = 5\n",
			wantErr: []string{"callbook.cache_ttl", "5"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := writeConfig(t, tt.content)
			c, res, err := Load(p, true)
			if tt.wantErr != nil {
				require.Error(t, err)
				for _, s := range tt.wantErr {
					assert.Contains(t, err.Error(), s)
				}
				return
			}
			require.NoError(t, err)
			assert.Empty(t, res.Warnings)
			assert.Equal(t, tt.want, c.Callbook)
		})
	}
}

func TestLoadLoTW(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    LoTW
	}{
		{
			name:    "zero when the table is absent",
			content: "",
			want:    LoTW{},
		},
		{
			name: "all keys, with callsigns upper-cased",
			content: `[lotw]
username = "W1AW"
password = "secret"

[lotw.certificates]
w1aw     = "~/.config/jstlogger/lotw/W1AW.p12"
"W1AW/4" = "/path/to/W1AW-4.p12"
`,
			want: LoTW{
				Username: "W1AW",
				Password: "secret",
				Certificates: map[string]string{
					"W1AW":   "~/.config/jstlogger/lotw/W1AW.p12",
					"W1AW/4": "/path/to/W1AW-4.p12",
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, res := load(t, tt.content)
			assert.Empty(t, res.Warnings)
			assert.Equal(t, tt.want, c.LoTW)
		})
	}
}

func TestLoadStationCounty(t *testing.T) {
	c, res := load(t, "[stations.home]\ncallsign = \"W1AW\"\ncounty = \"Deschutes\"\n")
	assert.Empty(t, res.Warnings)
	assert.Equal(t, "Deschutes", c.Stations["home"].County)
}

func TestLoadListeners(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    map[string]Listener
	}{
		{
			name:    "section absent",
			content: "",
			want:    nil,
		},
		{
			name: "all keys",
			content: `[listeners.wsjtx]
protocol  = "wsjtx"
address   = "224.0.0.1:2237"
interface = "lo0"
tags      = ["wsjtx", "ft8"]
`,
			want: map[string]Listener{
				"wsjtx": {Protocol: ProtocolWSJTX, Address: "224.0.0.1:2237", Interface: "lo0", Tags: []string{"wsjtx", "ft8"}},
			},
		},
		{
			name:    "unset address gets the default",
			content: "[listeners.wsjtx]\nprotocol = \"wsjtx\"\n",
			want:    map[string]Listener{"wsjtx": {Protocol: ProtocolWSJTX, Address: DefaultListenerAddress}},
		},
		{
			name:    "empty table still produces an entry",
			content: "[listeners.wsjtx]\n",
			want:    map[string]Listener{"wsjtx": {Address: DefaultListenerAddress}},
		},
		{
			name:    "explicit empty address is kept so validation can reject it",
			content: "[listeners.wsjtx]\naddress = \"\"\n",
			want:    map[string]Listener{"wsjtx": {}},
		},
		{
			name:    "highlight fills in unset colors",
			content: "[listeners.wsjtx]\nprotocol = \"wsjtx\"\nhighlight = true\n",
			want: map[string]Listener{"wsjtx": {
				Protocol: ProtocolWSJTX, Address: DefaultListenerAddress, Highlight: true,
				Colors: DefaultHighlightColors,
			}},
		},
		{
			name: "highlight keeps set colors, even empty ones",
			content: `[listeners.wsjtx]
protocol  = "wsjtx"
highlight = true
[listeners.wsjtx.colors.new]
background = "#00FF00"
[listeners.wsjtx.colors.worked]
background = ""
foreground = "#123456"
[listeners.wsjtx.colors.new_entity]
background = ""
foreground = "#abcdef"
`,
			want: map[string]Listener{"wsjtx": {
				Protocol: ProtocolWSJTX, Address: DefaultListenerAddress, Highlight: true,
				Colors: HighlightColors{
					New:            HighlightColor{Background: "#00FF00", Foreground: DefaultHighlightColors.New.Foreground},
					Worked:         HighlightColor{Foreground: "#123456"},
					WorkedBandMode: DefaultHighlightColors.WorkedBandMode,
					NewEntity:      HighlightColor{Foreground: "#abcdef"},
					NewEntityBand:  DefaultHighlightColors.NewEntityBand,
					NewEntityMode:  DefaultHighlightColors.NewEntityMode,
				},
			}},
		},
		{
			name:    "no highlight leaves colors unset",
			content: "[listeners.wsjtx]\nprotocol = \"wsjtx\"\n[listeners.wsjtx.colors.new]\nbackground = \"#00ff00\"\n",
			want: map[string]Listener{"wsjtx": {
				Protocol: ProtocolWSJTX, Address: DefaultListenerAddress,
				Colors: HighlightColors{New: HighlightColor{Background: "#00ff00"}},
			}},
		},
		{
			name:    "names are lowercased",
			content: "[listeners.WSJTX]\nprotocol = \"wsjtx\"\n",
			want:    map[string]Listener{"wsjtx": {Protocol: ProtocolWSJTX, Address: DefaultListenerAddress}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, res := load(t, tt.content)
			assert.Empty(t, res.Warnings)
			assert.Equal(t, tt.want, c.Listeners)
		})
	}
}

func TestLoadListenerUnknownKeyWarning(t *testing.T) {
	_, res := load(t, "[listeners.wsjtx]\nprotocl = \"wsjtx\"\n")
	assert.Equal(t, []string{`unknown key "listeners.wsjtx.protocl"`}, res.Warnings)
}
