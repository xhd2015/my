package files

import (
	"strings"

	"github.com/xhd2015/dot-pkgs/go-pkgs/pathfmt"
	libfiles "github.com/xhd2015/my/lib/files"
)

// pathDisplay formats human-facing paths for CLI stdout/stderr.
type pathDisplay struct {
	expandEnv bool
	env       []string
}

func newPathDisplay(expandEnv bool, displayEnv []string) pathDisplay {
	return pathDisplay{expandEnv: expandEnv, env: displayEnv}
}

func (d pathDisplay) format(p string) string {
	if d.expandEnv {
		return pathfmt.TildeHome(p)
	}
	if d.env != nil {
		return pathfmt.ShortEnvFrom(p, d.env)
	}
	return pathfmt.ShortEnv(p)
}

func resolvePath(path string) (string, error) {
	return libfiles.NormalizePath(path)
}

func resolveConfigDir(opts Options) (string, error) {
	if opts.ConfigDir != "" {
		return opts.ConfigDir, nil
	}
	return libfiles.DefaultConfigDir()
}

func formatListLine(e libfiles.Entry, disp pathDisplay) string {
	line := disp.format(e.Path)
	var tags []string
	if !e.Exists {
		tags = append(tags, "missing")
	}
	if note := strings.TrimSpace(e.Note); note != "" {
		tags = append(tags, note)
	}
	if len(tags) == 0 {
		return line
	}
	return line + "  (" + strings.Join(tags, "; ") + ")"
}
