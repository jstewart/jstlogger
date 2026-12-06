package config

import (
	"bytes"
	"testing"
	"time"

	"github.com/jstewart/jstlogger/internal/indexfmt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// wantDefaultTemplate is the "Default Config File" from issue #2, verbatim.
const wantDefaultTemplate = `# jstlogger configuration
# Run ` + "`jstlogger --print-default-config`" + ` to see every available option.

default_station = "home"

[stations.home]
name       = "Home QTH"
callsign   = ""   # Required, e.g. "N0CALL"
gridsquare = ""   # Required, e.g. "CM87WJ"

# Callbook lookup: the QRZ.com and HamQTH accounts used to look up calls.
# [callbook]
# services  = ["qrz", "hamqth"]   # Tried in order until one finds the call; empty disables lookups
# cache_ttl = "168h"              # How long to keep a found call; "0" keeps it for the session only
#
# [callbook.qrz]
# username  = "W1AW"
# password  = "..."               # Or set JSTLOGGER_QRZ_PASSWORD
# full_name = false               # true adds the last name to the first name
#
# [callbook.hamqth]
# username = "w1aw"
# password = "..."                # Or set JSTLOGGER_HAMQTH_PASSWORD
`

// wantFullExample is the "Full Configuration Example" from issue #2, verbatim.
const wantFullExample = `default_station = "home"   # Station used when --station is not given

[stations.home]
name        = "Home QTH"
callsign    = "N0CALL"
dxcc        = 291          # ADIF entity code (291 = USA)
cq_zone     = 3
itu_zone    = 6
gridsquare  = "CM87WJ"
state       = "CA"         # Primary subdivision; only for some countries
county      = "Alameda"    # Secondary subdivision; LoTW needs it for US stations
city        = "Your City"
rig_profile = "ic7300"     # Falls back to rig.profile when unset

[stations.portable]
name        = "Portable"
callsign    = "N0CALL/P"
dxcc        = 291
cq_zone     = 3
itu_zone    = 6
gridsquare  = "CM88"
rig_profile = "portable"
# Default xOTA references for this station.
# Override at runtime with --pota, --sota, --iota, --wwff.
pota_references = ["US-1234", "US-5678"]   # Multiple parks ("two-fer")
sota_reference  = "W6/NC-001"
iota_reference  = "NA-146"
wwff_reference  = "KFF-1234"

[rig]
profile       = "ic7300"   # Used when the station sets no rig_profile
poll_interval = "1s"

[rig.profiles.ic7300]
name    = "IC-7300"        # Shown in the header; defaults to the profile name
backend = "rigctld"        # "none" | "rigctld"  (later: "flrig")
host    = "localhost"
port    = 4532

  # Optional: let jstlogger start rigctld itself.
  # Leave this out if you already run rigctld (e.g. for WSJT-X).
  [rig.profiles.ic7300.spawn]
  model  = 3073                       # Hamlib model number; list with ` + "`rigctl -l`" + `
  device = "/dev/cu.SLAB_USBtoUART"   # Linux: /dev/ttyUSB0
  baud   = 19200

[rig.profiles.portable]
backend = "rigctld"
host    = "localhost"
port    = 4533

[logbook]
# path = "/path/to/logbook.db"   # Default: $XDG_DATA_HOME/jstlogger/logbook.db
distance_unit = "mi"             # "mi" | "km"

[index]
# Columns of the QSO index; see https://jstewart.github.io/jstlogger/docs/using/index-format/
format            = "%Z %-10{%Y-%m-%d} %-5{%H:%M} %-10c %-6m %-5s %-5r %-5b %-*C %-10S"
pager_index_lines = 10   # Index rows kept above the QSO pager
sort              = "reverse-date"   # date | call | band | mode | country | state | continent, oldest or A to Z first; a "reverse-" prefix flips it

[ui]
background = "auto"   # "auto" | "dark" | "light"; auto asks the terminal and assumes dark if it doesn't answer

# [callbook]
# services  = ["qrz", "hamqth"]   # Tried in order until one finds the call; empty disables lookups
# cache_ttl = "168h"              # How long to keep a found call; "0" keeps it for the session only
#
# [callbook.qrz]
# username  = "W1AW"
# password  = "..."               # Or set JSTLOGGER_QRZ_PASSWORD
# full_name = false               # true adds the last name to the first name
#
# [callbook.hamqth]
# username = "w1aw"
# password = "..."                # Or set JSTLOGGER_HAMQTH_PASSWORD

# [lotw]                          # Sync QSOs with ARRL's Logbook of The World
# username = "W1AW"
# password = "..."                # Or set JSTLOGGER_LOTW_PASSWORD
#
# [lotw.certificates]             # Callsign -> .p12 exported from TQSL with no password; chmod 600 it
# W1AW     = "~/.config/jstlogger/lotw/W1AW.p12"   # Default directory: $XDG_CONFIG_HOME/jstlogger/lotw
# "W1AW/4" = "/path/to/W1AW-4.p12"

# [listeners.wsjtx]                # Log the QSOs WSJT-X sends over UDP
# protocol  = "wsjtx"              # "wsjtx"
# address   = "224.0.0.1:2237"     # WSJT-X's UDP Server; loopback or multicast IP:port, default "127.0.0.1:2237"
# interface = "lo0"                # Multicast only: the interface to join the group on
# tags      = ["wsjtx"]            # Added to each logged QSO
# highlight = true                 # Highlight decoded calls in WSJT-X by whether you've worked them
#
# [listeners.wsjtx.colors.worked]  # Worked before, but not on this band and mode
# background = "#fff59d"           # "#rrggbb", or "" to keep WSJT-X's color
# foreground = ""
#
# [listeners.wsjtx.colors.worked_band_mode]  # Worked on this band and mode
# background = ""
# foreground = "#9e9e9e"
#
# [listeners.wsjtx.colors.new]     # Never worked; not highlighted by default
# background = ""
# foreground = ""
#
# [listeners.wsjtx.colors.new_entity]       # DXCC entity never worked (ATNO)
# background = "#f48fb1"
# foreground = ""
#
# [listeners.wsjtx.colors.new_entity_band]  # DXCC entity not worked on this band
# background = "#ffcc80"
# foreground = ""
#
# [listeners.wsjtx.colors.new_entity_mode]  # DXCC entity not worked in this mode's class
# background = "#80deea"
# foreground = ""
`

func TestDefaultTemplateMatchesIssue(t *testing.T) {
	assert.Equal(t, wantDefaultTemplate, string(DefaultTemplate))
}

func TestFullExampleMatchesIssue(t *testing.T) {
	assert.Equal(t, wantFullExample, string(FullExample))
}

func TestWriteFullExample(t *testing.T) {
	var buf bytes.Buffer
	require.NoError(t, WriteFullExample(&buf))
	assert.Equal(t, wantFullExample, buf.String())
}

func TestFullExampleLoads(t *testing.T) {
	c, res := load(t, string(FullExample))

	assert.Empty(t, res.Warnings)
	assert.Equal(t, Config{
		DefaultStation: "home",
		Stations: map[string]Station{
			"home": {
				Name:       "Home QTH",
				Callsign:   "N0CALL",
				DXCC:       291,
				CQZone:     3,
				ITUZone:    6,
				Gridsquare: "CM87WJ",
				State:      "CA",
				County:     "Alameda",
				City:       "Your City",
				RigProfile: "ic7300",
			},
			"portable": {
				Name:           "Portable",
				Callsign:       "N0CALL/P",
				DXCC:           291,
				CQZone:         3,
				ITUZone:        6,
				Gridsquare:     "CM88",
				RigProfile:     "portable",
				POTAReferences: []string{"US-1234", "US-5678"},
				SOTAReference:  "W6/NC-001",
				IOTAReference:  "NA-146",
				WWFFReference:  "KFF-1234",
			},
		},
		Rig: Rig{
			Profile:      "ic7300",
			PollInterval: time.Second,
			Profiles: map[string]RigProfile{
				"ic7300": {
					Name:    "IC-7300",
					Backend: BackendRigctld,
					Host:    "localhost",
					Port:    4532,
					Spawn:   &Spawn{Model: 3073, Device: "/dev/cu.SLAB_USBtoUART", Baud: 19200},
				},
				"portable": {Backend: BackendRigctld, Host: "localhost", Port: 4533},
			},
		},
		Logbook:  Logbook{DistanceUnit: DistanceUnitMi},
		UI:       UI{Background: BackgroundAuto},
		Index:    Index{Format: indexfmt.Default, PagerIndexLines: 10, Sort: "reverse-date"},
		Callbook: Callbook{CacheTTL: DefaultCallbookCacheTTL},
	}, c)
}
