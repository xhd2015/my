package skills

import (
	"fmt"
	"io"
	"path/filepath"
	"sort"
	"text/tabwriter"
)

func runList(stdout, stderr io.Writer, f *File, disp pathDisplay) int {
	paths, empty := collectSkillFiles(f, stderr, disp)
	if empty {
		fmt.Fprintln(stderr, "error: no skill dirs registered")
		fmt.Fprintln(stderr, "hint: register a root with: my skills --add-dir <DIR>")
		return 1
	}
	for _, p := range paths {
		fmt.Fprintln(stdout, disp.format(p))
	}
	fmt.Fprintf(stdout, "%d skills\n", len(paths))
	return 0
}

// collectSkillFiles returns unique absolute …/SKILL.md paths (sorted).
// empty is true when the registry has no roots and no points.
// Missing-root warnings are written to stderr via disp.
func collectSkillFiles(f *File, stderr io.Writer, disp pathDisplay) (paths []string, empty bool) {
	if len(f.SkillDirs) == 0 && len(f.Points) == 0 {
		return nil, true
	}
	found, missing := discoverAll(f, stderr)
	for _, m := range missing {
		fmt.Fprintf(stderr, "warning: skill dir missing: %s\n", disp.format(m))
	}
	seen := make(map[string]struct{})
	add := func(p string) {
		if p == "" {
			return
		}
		if _, ok := seen[p]; ok {
			return
		}
		seen[p] = struct{}{}
		paths = append(paths, p)
	}
	for _, s := range found {
		add(s.SkillMD)
	}
	pointNames := make([]string, 0, len(f.Points))
	for name := range f.Points {
		pointNames = append(pointNames, name)
	}
	sort.Strings(pointNames)
	for _, name := range pointNames {
		add(filepath.Join(f.Points[name].Path, "SKILL.md"))
	}
	sort.Strings(paths)
	return paths, false
}

func runListDirs(stdout io.Writer, f *File, disp pathDisplay) int {
	if len(f.SkillDirs) == 0 {
		fmt.Fprintln(stdout, "(no skill dirs registered)")
		return 0
	}
	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "PATH\tNOTE\tADDED_AT")
	for _, d := range f.SkillDirs {
		fmt.Fprintf(tw, "%s\t%s\t%s\n", disp.format(d.Path), d.Note, d.AddedAt)
	}
	_ = tw.Flush()
	return 0
}
