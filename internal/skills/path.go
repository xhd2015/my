package skills

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/xhd2015/dot-pkgs/go-pkgs/pathfmt"
)

// displayPath returns the human-facing form of a path for CLI stdout/stderr.
// Config storage and filesystem operations keep absolute paths.
func displayPath(p string) string {
	return pathfmt.TildeHome(p)
}

// resolvePath expands ~ and returns an absolute path.
// Does not chdir; relative paths are resolved against the process cwd.
func resolvePath(path string) (string, error) {
	if strings.HasPrefix(path, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if path == "~" {
			path = home
		} else if strings.HasPrefix(path, "~/") {
			path = filepath.Join(home, path[2:])
		}
	}
	if !filepath.IsAbs(path) {
		cwd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		path = filepath.Join(cwd, path)
	}
	return filepath.Abs(path)
}
