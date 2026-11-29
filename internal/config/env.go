package config

import (
	"fmt"
	"os"
	"runtime"
)

// Environment variables that override passwords from the config file.
const (
	// EnvQRZPassword overrides callbook.qrz.password.
	EnvQRZPassword = "JSTLOGGER_QRZ_PASSWORD"
	// EnvHamQTHPassword overrides callbook.hamqth.password.
	EnvHamQTHPassword = "JSTLOGGER_HAMQTH_PASSWORD"
	// EnvLoTWPassword overrides lotw.password.
	EnvLoTWPassword = "JSTLOGGER_LOTW_PASSWORD"
)

// ApplyEnv overrides config values from the environment, read through
// getenv. A non-empty EnvQRZPassword, EnvHamQTHPassword or EnvLoTWPassword
// replaces the matching password; an empty one leaves the file's value.
func (c *Config) ApplyEnv(getenv func(string) string) {
	if pw := getenv(EnvQRZPassword); pw != "" {
		c.Callbook.QRZ.Password = pw
	}
	if pw := getenv(EnvHamQTHPassword); pw != "" {
		c.Callbook.HamQTH.Password = pw
	}
	if pw := getenv(EnvLoTWPassword); pw != "" {
		c.LoTW.Password = pw
	}
}

// PermissionWarning returns a warning when the config file at path is
// readable by group or others, since it may hold callbook or LoTW
// passwords. It returns "" otherwise, and always on Windows, where Unix file
// modes do not apply.
func PermissionWarning(path string) (string, error) {
	if runtime.GOOS == "windows" {
		return "", nil
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", fmt.Errorf("checking config file permissions: %w", err)
	}
	if info.Mode().Perm()&0o077 == 0 {
		return "", nil
	}
	return fmt.Sprintf("readable by group or others (mode %04o); it may hold passwords, so run chmod 600 %s", info.Mode().Perm(), path), nil
}
