package config

import (
	"errors"
	"path/filepath"
)

// homeDir returns the user's home directory: $HOME, or %USERPROFILE% when
// HOME is unset or empty, as it usually is on Windows. It returns "" when
// neither is set. getenv is usually os.Getenv; tests inject their own.
func homeDir(getenv func(string) string) string {
	if home := getenv("HOME"); home != "" {
		return home
	}
	return getenv("USERPROFILE")
}

// DefaultPath returns the default config file location,
// $XDG_CONFIG_HOME/jstlogger/config.toml, falling back to
// $HOME/.config/jstlogger/config.toml when XDG_CONFIG_HOME is unset or empty.
// Without $HOME, as on Windows, %USERPROFILE% stands in for it. It deliberately ignores os.UserConfigDir so the path is the same on every
// platform. getenv is usually os.Getenv; tests inject their own.
func DefaultPath(getenv func(string) string) (string, error) {
	base := getenv("XDG_CONFIG_HOME")
	if base == "" {
		home := homeDir(getenv)
		if home == "" {
			return "", errors.New("cannot determine config directory: none of $XDG_CONFIG_HOME, $HOME or %USERPROFILE% is set")
		}
		base = filepath.Join(home, ".config")
	}
	return filepath.Join(base, "jstlogger", "config.toml"), nil
}

// DefaultLoTWCertDir returns the suggested directory for LoTW certificates,
// $XDG_CONFIG_HOME/jstlogger/lotw, falling back to
// $HOME/.config/jstlogger/lotw when XDG_CONFIG_HOME is unset or empty, with
// %USERPROFILE% standing in for an unset $HOME. It sits next to DefaultPath. getenv is usually os.Getenv; tests inject their
// own.
func DefaultLoTWCertDir(getenv func(string) string) (string, error) {
	cfg, err := DefaultPath(getenv)
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(cfg), "lotw"), nil
}

// DebugLogPath returns the location of the --debug log,
// $XDG_STATE_HOME/jstlogger/debug.log, falling back to
// $HOME/.local/state/jstlogger/debug.log when XDG_STATE_HOME is unset or
// empty, with %USERPROFILE% standing in for an unset $HOME. getenv is usually os.Getenv; tests inject their own.
func DebugLogPath(getenv func(string) string) (string, error) {
	base := getenv("XDG_STATE_HOME")
	if base == "" {
		home := homeDir(getenv)
		if home == "" {
			return "", errors.New("cannot determine state directory: none of $XDG_STATE_HOME, $HOME or %USERPROFILE% is set")
		}
		base = filepath.Join(home, ".local", "state")
	}
	return filepath.Join(base, "jstlogger", "debug.log"), nil
}

// LogbookPath returns the default logbook database location,
// $XDG_DATA_HOME/jstlogger/logbook.db, falling back to
// $HOME/.local/share/jstlogger/logbook.db when XDG_DATA_HOME is unset or
// empty, with %USERPROFILE% standing in for an unset $HOME. getenv is usually os.Getenv; tests inject their own.
func LogbookPath(getenv func(string) string) (string, error) {
	base := getenv("XDG_DATA_HOME")
	if base == "" {
		home := homeDir(getenv)
		if home == "" {
			return "", errors.New("cannot determine data directory: none of $XDG_DATA_HOME, $HOME or %USERPROFILE% is set")
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "jstlogger", "logbook.db"), nil
}
