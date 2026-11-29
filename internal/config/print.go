package config

import (
	"fmt"
	"io"

	"github.com/pelletier/go-toml/v2"
)

// maskedPassword replaces a non-empty password in WriteTOML's output.
const maskedPassword = "********"

// tomlConfig mirrors Config for encoding, with rig.poll_interval and
// callbook.cache_ttl as duration strings so the output can be loaded again.
type tomlConfig struct {
	DefaultStation string                  `toml:"default_station"`
	Stations       map[string]tomlStation  `toml:"stations"`
	Rig            tomlRig                 `toml:"rig"`
	Logbook        tomlLogbook             `toml:"logbook"`
	Index          Index                   `toml:"index"`
	Callbook       tomlCallbook            `toml:"callbook"`
	LoTW           tomlLoTW                `toml:"lotw"`
	UI             UI                      `toml:"ui"`
	Listeners      map[string]tomlListener `toml:"listeners,omitempty"`
}

// tomlListener mirrors Listener for encoding. It must stay convertible to
// and from Listener; it differs only in omitting an unset interface, tags,
// highlight and colors, as tomlStation omits pota_references. Colors are
// written whole when any is set, so an empty one loads back empty rather
// than as its default; see WriteTOML for when none is set.
type tomlListener struct {
	Protocol  string          `toml:"protocol"`
	Address   string          `toml:"address"`
	Interface string          `toml:"interface,omitempty"`
	Tags      []string        `toml:"tags,omitempty"`
	Highlight bool            `toml:"highlight,omitempty"`
	Colors    HighlightColors `toml:"colors,omitempty"`
}

// tomlCallbook mirrors Callbook for encoding, with cache_ttl as a duration
// string. Its accounts carry masked passwords. An unset services list is
// omitted, as tomlStation omits pota_references.
type tomlCallbook struct {
	Services []string        `toml:"services,omitempty"`
	CacheTTL string          `toml:"cache_ttl"`
	QRZ      QRZAccount      `toml:"qrz"`
	HamQTH   CallbookAccount `toml:"hamqth"`
}

// tomlLoTW mirrors LoTW for encoding. It carries a masked password and
// omits an empty certificates table, as tomlStation omits pota_references.
type tomlLoTW struct {
	Username     string            `toml:"username"`
	Password     string            `toml:"password"`
	Certificates map[string]string `toml:"certificates,omitempty"`
}

// tomlLogbook mirrors Logbook for encoding, omitting an empty path so the
// printed config keeps using the default location.
type tomlLogbook struct {
	Path         string `toml:"path,omitempty"`
	DistanceUnit string `toml:"distance_unit"`
}

// tomlStation mirrors Station for encoding. It must stay convertible to and
// from Station; it differs only in omitting an unset pota_references, which
// would otherwise print as [] and load back as an empty, non-nil slice.
type tomlStation struct {
	Name           string   `toml:"name"`
	Callsign       string   `toml:"callsign"`
	Gridsquare     string   `toml:"gridsquare"`
	DXCC           int      `toml:"dxcc"`
	CQZone         int      `toml:"cq_zone"`
	ITUZone        int      `toml:"itu_zone"`
	State          string   `toml:"state"`
	County         string   `toml:"county"`
	City           string   `toml:"city"`
	RigProfile     string   `toml:"rig_profile"`
	POTAReferences []string `toml:"pota_references,omitempty"`
	SOTAReference  string   `toml:"sota_reference"`
	IOTAReference  string   `toml:"iota_reference"`
	WWFFReference  string   `toml:"wwff_reference"`
}

// tomlRig mirrors Rig for encoding.
type tomlRig struct {
	Profile      string                `toml:"profile"`
	PollInterval string                `toml:"poll_interval"`
	Profiles     map[string]RigProfile `toml:"profiles"`
}

// WriteTOML writes c to w as TOML that Load accepts, with rig.poll_interval
// and callbook.cache_ttl as duration strings (e.g. "1s"). Absent [spawn]
// tables, an empty logbook.path, and unset listener interfaces, tags,
// highlight and colors, and an empty lotw.certificates table are omitted.
// Non-empty callbook and LoTW passwords are written as "********", so a
// config holding passwords does not round trip. Nor does a highlighting
// listener with every color empty: its colors are omitted, and load back
// as the defaults.
func WriteTOML(w io.Writer, c Config) error {
	tc := tomlConfig{
		DefaultStation: c.DefaultStation,
		Stations:       make(map[string]tomlStation, len(c.Stations)),
		Rig: tomlRig{
			Profile:      c.Rig.Profile,
			PollInterval: c.Rig.PollInterval.String(),
			Profiles:     c.Rig.Profiles,
		},
		Logbook: tomlLogbook(c.Logbook),
		Index:   c.Index,
		UI:      c.UI,
		Callbook: tomlCallbook{
			Services: c.Callbook.Services,
			CacheTTL: c.Callbook.CacheTTL.String(),
			QRZ:      c.Callbook.QRZ,
			HamQTH:   c.Callbook.HamQTH,
		},
	}
	tc.Callbook.QRZ.Password = mask(tc.Callbook.QRZ.Password)
	tc.Callbook.HamQTH.Password = mask(tc.Callbook.HamQTH.Password)
	tc.LoTW = tomlLoTW(c.LoTW)
	tc.LoTW.Password = mask(tc.LoTW.Password)
	for name, s := range c.Stations {
		tc.Stations[name] = tomlStation(s)
	}
	if len(c.Listeners) > 0 {
		tc.Listeners = make(map[string]tomlListener, len(c.Listeners))
		for name, l := range c.Listeners {
			tc.Listeners[name] = tomlListener(l)
		}
	}
	if err := toml.NewEncoder(w).Encode(tc); err != nil {
		return fmt.Errorf("writing config as TOML: %w", err)
	}
	return nil
}

// mask returns maskedPassword for a non-empty password and "" otherwise.
func mask(password string) string {
	if password == "" {
		return ""
	}
	return maskedPassword
}
