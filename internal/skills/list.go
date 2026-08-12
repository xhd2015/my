package skills

import (
	"fmt"
	"io"
	"sort"
	"text/tabwriter"
)

type listRow struct {
	Name   string
	Source string
	Path   string
}

func runList(stdout, stderr io.Writer, f *File) int {
	if len(f.SkillDirs) == 0 && len(f.Points) == 0 {
		fmt.Fprintln(stderr, "error: no skill dirs registered")
		fmt.Fprintln(stderr, "hint: register a root with: my skills --add-dir <DIR>")
		return 1
	}

	var rows []listRow
	found, missing := discoverAll(f, stderr)
	for _, m := range missing {
		fmt.Fprintf(stderr, "warning: skill dir missing: %s\n", displayPath(m))
	}
	for _, s := range found {
		rows = append(rows, listRow{
			Name:   s.Name,
			Source: "dir",
			Path:   s.Path,
		})
	}
	// points
	pointNames := make([]string, 0, len(f.Points))
	for name := range f.Points {
		pointNames = append(pointNames, name)
	}
	sort.Strings(pointNames)
	for _, name := range pointNames {
		pe := f.Points[name]
		rows = append(rows, listRow{
			Name:   name,
			Source: "point",
			Path:   pe.Path,
		})
	}

	// stable-ish order: sort by source then name then path
	sort.SliceStable(rows, func(i, j int) bool {
		if rows[i].Source != rows[j].Source {
			return rows[i].Source < rows[j].Source
		}
		if rows[i].Name != rows[j].Name {
			return rows[i].Name < rows[j].Name
		}
		return rows[i].Path < rows[j].Path
	})

	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "NAME\tSOURCE\tPATH")
	for _, r := range rows {
		fmt.Fprintf(tw, "%s\t%s\t%s\n", r.Name, r.Source, displayPath(r.Path))
	}
	_ = tw.Flush()
	fmt.Fprintf(stdout, "%d skills\n", len(rows))
	return 0
}

func runListDirs(stdout io.Writer, f *File) int {
	if len(f.SkillDirs) == 0 {
		fmt.Fprintln(stdout, "(no skill dirs registered)")
		return 0
	}
	tw := tabwriter.NewWriter(stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(tw, "PATH\tNOTE\tADDED_AT")
	for _, d := range f.SkillDirs {
		fmt.Fprintf(tw, "%s\t%s\t%s\n", displayPath(d.Path), d.Note, d.AddedAt)
	}
	_ = tw.Flush()
	return 0
}
