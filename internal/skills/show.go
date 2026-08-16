package skills

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func runShow(stdout, stderr io.Writer, f *File, name string, headerOnly bool, disp pathDisplay) int {
	skillDir, skillMD, errMsg, ambiguous := resolveName(name, f, stderr, disp)
	if errMsg != "" {
		fmt.Fprintln(stderr, errMsg)
		for _, c := range ambiguous {
			fmt.Fprintf(stderr, "  %s\n", c)
		}
		return 1
	}
	_ = skillDir

	data, err := os.ReadFile(skillMD)
	if err != nil {
		fmt.Fprintf(stderr, "error: reading skill: %v\n", err)
		return 1
	}
	content := string(data)
	shown := disp.format(skillMD)

	if headerOnly {
		fm, ok := extractFrontmatter(content)
		fmt.Fprintln(stdout, shown)
		fmt.Fprintln(stdout)
		if !ok {
			fmt.Fprintln(stderr, "warning: no YAML frontmatter")
			return 0
		}
		// print frontmatter block including fences
		// Ensure trailing newline
		block := "---\n" + fm + "\n---\n"
		fmt.Fprint(stdout, block)
		return 0
	}

	// path + blank + body, trailing newline
	fmt.Fprintln(stdout, shown)
	fmt.Fprintln(stdout)
	// write body ensuring trailing newline
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	fmt.Fprint(stdout, content)
	return 0
}
