package templates

import (
	"fmt"
	"io"
	"sort"
	"text/tabwriter"

	libtemplates "github.com/xhd2015/my/lib/templates"
)

func runList(stdout, stderr io.Writer, f *File, disp pathDisplay) int {
	paths, empty := collectTemplateFiles(f, stderr, disp)
	if empty {
		fmt.Fprintln(stderr, "error: no template dirs registered")
		fmt.Fprintln(stderr, "hint: register a root with: my templates --add-dir <DIR>")
		return 1
	}
	for _, p := range paths {
		fmt.Fprintln(stdout, disp.format(p))
	}
	fmt.Fprintf(stdout, "%d templates\n", len(paths))
	return 0
}

func collectTemplateFiles(f *File, stderr io.Writer, disp pathDisplay) (paths []string, empty bool) {
	if len(f.TemplateDirs) == 0 {
		return nil, true
	}
	found, missing := libtemplates.Discover(f)
	for _, m := range missing {
		fmt.Fprintf(stderr, "warning: template dir missing: %s\n", disp.format(m))
	}
	seen := make(map[string]struct{})
	for _, t := range found {
		if _, ok := seen[t.Path]; ok {
			continue
		}
		seen[t.Path] = struct{}{}
		paths = append(paths, t.Path)
	}
	sort.Strings(paths)
	return paths, false
}

func runListDirs(stdout io.Writer, f *File, disp pathDisplay) int {
	if len(f.TemplateDirs) == 0 {
		fmt.Fprintln(stdout, "(no template dirs registered)")
		return 0
	}
	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "PATH\tNOTE\tADDED_AT")
	for _, d := range f.TemplateDirs {
		fmt.Fprintf(tw, "%s\t%s\t%s\n", disp.format(d.Path), d.Note, d.AddedAt)
	}
	_ = tw.Flush()
	return 0
}
