package config

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/go-viper/mapstructure/v2"
	"github.com/spf13/viper"

	"github.com/jstewart/jstlogger/internal/callsign"
	"github.com/jstewart/jstlogger/internal/logbook"
)

// LoadResult describes what Load did besides producing a Config.
type LoadResult struct {
	// Path is the config file that was loaded.
	Path string
	// Created reports whether Load wrote DefaultTemplate to Path because the
	// file did not exist (first run).
	Created bool
	// Warnings lists non-fatal problems, such as unknown keys, sorted.
	Warnings []string
}

// unusedKeyReplacer turns mapstructure's "stations[home].colour" notation
// into the dotted "stations.home.colour" form used in the config file.
var unusedKeyReplacer = strings.NewReplacer("[", ".", "]", "")

// Load reads the TOML config file at path and merges it over the defaults in
// code. It does not validate the result; call Config.Validate for that.
//
// If the file does not exist and explicit is false (no -c flag), Load creates
// its directory (0700), writes DefaultTemplate (0600) and loads that. If
// explicit is true, a missing file is an error wrapping fs.ErrNotExist. An
// existing file is never modified.
//
// Unknown keys are reported in LoadResult.Warnings rather than as errors.
// Station, rig profile and listener names, and the values that refer to
// them, are lowercased.
func Load(path string, explicit bool) (Config, LoadResult, error) {
	res := LoadResult{Path: path}

	created, err := ensureFile(path, explicit)
	if err != nil {
		return Config{}, res, err
	}
	res.Created = created

	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("toml")
	v.SetDefault("default_station", DefaultStationName)
	v.SetDefault("rig.poll_interval", DefaultPollInterval)
	v.SetDefault("logbook.distance_unit", DefaultDistanceUnit)
	v.SetDefault("index.format", DefaultIndexFormat)
	v.SetDefault("index.pager_index_lines", DefaultPagerIndexLines)
	v.SetDefault("index.sort", DefaultIndexSort)
	v.SetDefault("callbook.cache_ttl", DefaultCallbookCacheTTL)
	v.SetDefault("ui.background", DefaultBackground)

	if err := v.ReadInConfig(); err != nil {
		return Config{}, res, fmt.Errorf("reading config %s: %w", path, err)
	}

	poll, err := parseDuration("rig.poll_interval", `"1s"`, v.Get("rig.poll_interval"))
	if err != nil {
		return Config{}, res, fmt.Errorf("config %s: %w", path, err)
	}
	v.Set("rig.poll_interval", poll)

	ttl, err := parseDuration("callbook.cache_ttl", `"168h"`, v.Get("callbook.cache_ttl"))
	if err != nil {
		return Config{}, res, fmt.Errorf("config %s: %w", path, err)
	}
	v.Set("callbook.cache_ttl", ttl)

	lines, err := parsePagerIndexLines(v.Get("index.pager_index_lines"))
	if err != nil {
		return Config{}, res, fmt.Errorf("config %s: %w", path, err)
	}
	v.Set("index.pager_index_lines", lines)

	var c Config
	var md mapstructure.Metadata
	if err := v.Unmarshal(&c, func(dc *mapstructure.DecoderConfig) {
		dc.Metadata = &md
	}); err != nil {
		return Config{}, res, fmt.Errorf("decoding config %s: %w", path, err)
	}

	for _, k := range md.Unused {
		res.Warnings = append(res.Warnings, fmt.Sprintf("unknown key %q", unusedKeyReplacer.Replace(k)))
	}
	// An unknown sort only changes the starting order, so it is not fatal.
	if _, err := logbook.ParseSort(c.Index.Sort); err != nil {
		res.Warnings = append(res.Warnings, fmt.Sprintf("index.sort: unknown sort %q; using %q", c.Index.Sort, DefaultIndexSort))
		c.Index.Sort = DefaultIndexSort
	}
	slices.Sort(res.Warnings)

	applyEntryDefaults(v, &c)
	return c, res, nil
}

// ensureFile makes sure path exists, writing DefaultTemplate when it is
// missing and not explicit. It reports whether it created the file.
func ensureFile(path string, explicit bool) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return false, nil
	}
	if !errors.Is(err, fs.ErrNotExist) {
		return false, fmt.Errorf("checking config file: %w", err)
	}
	if explicit {
		return false, fmt.Errorf("config file not found: %w", err)
	}

	// The file may hold service passwords, so keep it and its directory
	// private.
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return false, fmt.Errorf("creating config directory: %w", err)
	}
	// O_EXCL: never overwrite a file that appeared since the Stat above.
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, fs.ErrExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("creating config file: %w", err)
	}
	_, werr := f.Write(DefaultTemplate)
	if err := errors.Join(werr, f.Close()); err != nil {
		return false, fmt.Errorf("writing config file %s: %w", path, err)
	}
	return true, nil
}

// parseDuration converts the raw value of the duration option key to a
// duration. The file must hold a duration string such as example; the code
// default is a time.Duration.
func parseDuration(key, example string, raw any) (time.Duration, error) {
	switch val := raw.(type) {
	case time.Duration:
		return val, nil
	case string:
		d, err := time.ParseDuration(val)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", key, err)
		}
		return d, nil
	default:
		return 0, fmt.Errorf("%s: want a duration string such as %s, got %v", key, example, raw)
	}
}

// parsePagerIndexLines checks that the raw index.pager_index_lines value is
// a whole number. Decoding alone would cut a fraction short or accept a
// numeric string.
func parsePagerIndexLines(raw any) (int, error) {
	switch val := raw.(type) {
	case int:
		return val, nil
	case int64:
		return int(val), nil
	default:
		return 0, fmt.Errorf("index.pager_index_lines: want a whole number of rows, got %v", raw)
	}
}

// applyEntryDefaults fills per-entry defaults that viper cannot express
// (the table key is dynamic), recovers empty tables that viper drops from
// Unmarshal (including listener tables, whose address defaults to
// DefaultListenerAddress, and whose colors default to
// DefaultHighlightColors when they highlight), lowercases values that
// refer to station or profile names, and normalizes
// logbook.distance_unit, callbook.services and ui.background. It also
// upper-cases the lotw.certificates callsigns, which viper lower-cases.
func applyEntryDefaults(v *viper.Viper, c *Config) {
	c.DefaultStation = strings.ToLower(c.DefaultStation)
	c.Rig.Profile = strings.ToLower(c.Rig.Profile)
	c.Logbook.DistanceUnit = strings.ToLower(strings.TrimSpace(c.Logbook.DistanceUnit))
	c.UI.Background = strings.ToLower(strings.TrimSpace(c.UI.Background))
	for i, s := range c.Callbook.Services {
		c.Callbook.Services[i] = strings.ToLower(strings.TrimSpace(s))
	}

	if len(c.LoTW.Certificates) > 0 {
		certs := make(map[string]string, len(c.LoTW.Certificates))
		for call, path := range c.LoTW.Certificates {
			certs[callsign.Normalize(call)] = path
		}
		c.LoTW.Certificates = certs
	}

	applyStationDefaults(v, c)
	applyRigProfileDefaults(v, c)
	applyListenerDefaults(v, c)
}

// applyStationDefaults adds each [stations.NAME] table, even an empty one,
// to c.Stations, names each station after its table unless it has a name,
// and lowercases its rig profile.
func applyStationDefaults(v *viper.Viper, c *Config) {
	ensureKeys(&c.Stations, v.GetStringMap("stations"))
	for name, s := range c.Stations {
		if s.Name == "" {
			s.Name = name
		}
		s.RigProfile = strings.ToLower(s.RigProfile)
		c.Stations[name] = s
	}
}

// applyRigProfileDefaults adds each [rig.profiles.NAME] table, even an
// empty one, to c.Rig.Profiles, and fills in the backend, host and port
// each profile leaves out. A profile with a spawn table gets a Spawn even
// when the table is empty.
func applyRigProfileDefaults(v *viper.Viper, c *Config) {
	ensureKeys(&c.Rig.Profiles, v.GetStringMap("rig.profiles"))
	for name, p := range c.Rig.Profiles {
		key := "rig.profiles." + name + "."
		if !v.IsSet(key + "backend") {
			p.Backend = BackendNone
		}
		if !v.IsSet(key + "host") {
			p.Host = DefaultHost
		}
		if !v.IsSet(key + "port") {
			p.Port = DefaultPort
		}
		if p.Spawn == nil && v.IsSet(key+"spawn") {
			p.Spawn = &Spawn{}
		}
		c.Rig.Profiles[name] = p
	}
}

// applyListenerDefaults adds each [listeners.NAME] table, even an empty
// one, to c.Listeners, and fills in the address and, for a listener that
// highlights calls, the colors each listener leaves out.
func applyListenerDefaults(v *viper.Viper, c *Config) {
	ensureKeys(&c.Listeners, v.GetStringMap("listeners"))
	for name, l := range c.Listeners {
		key := "listeners." + name + "."
		if !v.IsSet(key + "address") {
			l.Address = DefaultListenerAddress
		}
		if l.Highlight {
			applyHighlightDefaults(v, key+"colors.", &l.Colors)
		}
		c.Listeners[name] = l
	}
}

// ensureKeys adds each of names, the tables found under one key of the
// config file, to *m with V's zero value unless it is there already, so a
// table the decoder skips for being empty, such as [stations.home], still
// exists. *m is created only when a name is added to it.
func ensureKeys[V any](m *map[string]V, names map[string]any) {
	for name := range names {
		if _, ok := (*m)[name]; ok {
			continue
		}
		if *m == nil {
			*m = make(map[string]V)
		}
		(*m)[name] = *new(V)
	}
}

// applyHighlightDefaults fills in DefaultHighlightColors for each color
// under key, such as "listeners.wsjtx.colors.", that the config leaves
// unset. A color set to "" is kept.
func applyHighlightDefaults(v *viper.Viper, key string, c *HighlightColors) {
	for _, s := range []struct {
		name     string
		c        *HighlightColor
		defaults HighlightColor
	}{
		{"new", &c.New, DefaultHighlightColors.New},
		{"worked", &c.Worked, DefaultHighlightColors.Worked},
		{"worked_band_mode", &c.WorkedBandMode, DefaultHighlightColors.WorkedBandMode},
		{"new_entity", &c.NewEntity, DefaultHighlightColors.NewEntity},
		{"new_entity_band", &c.NewEntityBand, DefaultHighlightColors.NewEntityBand},
		{"new_entity_mode", &c.NewEntityMode, DefaultHighlightColors.NewEntityMode},
	} {
		if !v.IsSet(key + s.name + ".background") {
			s.c.Background = s.defaults.Background
		}
		if !v.IsSet(key + s.name + ".foreground") {
			s.c.Foreground = s.defaults.Foreground
		}
	}
}
