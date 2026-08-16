package skills

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/xhd2015/dot-pkgs/go-pkgs/pathfmt"
)

// pathDisplay formats human-facing paths for CLI stdout/stderr.
// Config storage and filesystem operations keep absolute paths.
type pathDisplay struct {
	expandEnv bool
	env       []string // nil → ShortEnv(os.Environ); non-nil → ShortEnvFrom
}

func newPathDisplay(expandEnv bool, displayEnv []string) pathDisplay {
	return pathDisplay{expandEnv: expandEnv, env: displayEnv}
}

// format returns the human-facing form of path p.
// --expand-env → TildeHome; else DisplayEnv != nil → ShortEnvFrom; else ShortEnv.
func (d pathDisplay) format(p string) string {
	if d.expandEnv {
		return pathfmt.TildeHome(p)
	}
	if d.env != nil {
		return pathfmt.ShortEnvFrom(p, d.env)
	}
	return pathfmt.ShortEnv(p)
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
