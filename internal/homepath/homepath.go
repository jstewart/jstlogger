// Package homepath expands a leading ~ in a file path to the user's home
// directory, the way a shell does, so every place that takes a path from
// the user treats ~ the same.
package homepath

import (
	"fmt"
	"os"
	"path/filepath"
)

// Expand returns path with a leading ~ replaced by the home directory that
// home returns. It expands only a bare "~" or a "~" followed by a path
// separator: "/" everywhere, and also "\" on Windows, so "~\marked.adi"
// works there. On other systems a backslash is an ordinary file name
// character, so "~\marked.adi" is left as is. Every other path, such as
// "~user/x" or "x/~/y", is returned unchanged without calling home.
//
// home is usually os.UserHomeDir. Expand returns an error naming path when
// home fails or returns an empty directory, rather than producing a
// relative path.
func Expand(path string, home func() (string, error)) (string, error) {
	if path != "~" && (len(path) < 2 || path[0] != '~' || !os.IsPathSeparator(path[1])) {
		return path, nil
	}
	dir, err := home()
	if err != nil {
		return "", fmt.Errorf("expand %s: %w", path, err)
	}
	if dir == "" {
		return "", fmt.Errorf("expand %s: home directory is empty", path)
	}
	return filepath.Join(dir, path[1:]), nil
}
