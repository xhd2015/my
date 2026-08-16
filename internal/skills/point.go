package skills

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

func runPointTo(stdout, stderr io.Writer, configDir string, f *File, name, toDir string, disp pathDisplay) int {
	abs, err := resolvePath(toDir)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	info, err := os.Stat(abs)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintf(stderr, "error: path not found: %s\n", disp.format(abs))
			return 1
		}
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	skillDir := abs
	if !info.IsDir() {
		// if file named SKILL.md → use parent
		if filepath.Base(abs) == "SKILL.md" {
			skillDir = filepath.Dir(abs)
		} else {
			fmt.Fprintf(stderr, "error: path is not a skill directory or SKILL.md: %s\n", disp.format(abs))
			return 1
		}
	}

	// require SKILL.md under skillDir
	if _, ok := skillMDValid(skillDir); !ok {
		fmt.Fprintf(stderr, "error: skill directory missing SKILL.md: %s\n", disp.format(skillDir))
		return 1
	}

	// normalize skillDir absolute
	skillDir, err = filepath.Abs(skillDir)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	if existing, ok := f.Points[name]; ok && existing.Path == skillDir {
		fmt.Fprintf(stderr, "warning: already pointed: %s -> %s\n", name, disp.format(skillDir))
		return 0
	}

	if f.Points == nil {
		f.Points = map[string]PointEntry{}
	}
	f.Points[name] = PointEntry{
		Path:    skillDir,
		AddedAt: time.Now().Format(time.RFC3339),
	}
	if err := saveConfig(configDir, f); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "pointed %s -> %s\n", name, disp.format(skillDir))
	return 0
}

func runUnpoint(stdout, stderr io.Writer, configDir string, f *File, name string) int {
	if _, ok := f.Points[name]; !ok {
		fmt.Fprintf(stderr, "error: point not found: %s\n", name)
		return 1
	}
	delete(f.Points, name)
	if err := saveConfig(configDir, f); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "unpointed %s\n", name)
	return 0
}
