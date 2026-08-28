package templates

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	libtemplates "github.com/xhd2015/my/lib/templates"
)

func runShow(stdout, stderr io.Writer, f *File, name string, disp pathDisplay) int {
	path, errMsg, ambiguous := resolveName(name, f, disp)
	if errMsg != "" {
		fmt.Fprintln(stderr, errMsg)
		for _, c := range ambiguous {
			fmt.Fprintf(stderr, "  %s\n", c)
		}
		return 1
	}

	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(stderr, "error: reading template: %v\n", err)
		return 1
	}
	content := string(data)
	shown := disp.format(path)

	fmt.Fprintln(stdout, shown)
	fmt.Fprintln(stdout)
	if !strings.HasSuffix(content, "\n") {
		content += "\n"
	}
	fmt.Fprint(stdout, content)
	return 0
}

func resolveName(name string, f *File, disp pathDisplay) (path string, errMsg string, ambiguous []string) {
	found, _ := libtemplates.Discover(f)

	type hit struct {
		stem string
		path string
		name string
	}
	hits := make([]hit, 0, len(found))
	for _, t := range found {
		stem := strings.TrimSuffix(filepath.Base(t.Path), filepath.Ext(t.Path))
		hits = append(hits, hit{stem: stem, path: t.Path, name: libtemplates.Title(t)})
	}

	var exactStem []hit
	for _, h := range hits {
		if h.stem == name {
			exactStem = append(exactStem, h)
		}
	}
	if len(exactStem) == 1 {
		return exactStem[0].path, "", nil
	}
	if len(exactStem) > 1 {
		cands := make([]string, len(exactStem))
		for i, h := range exactStem {
			cands[i] = h.stem + " (" + disp.format(h.path) + ")"
		}
		return "", "error: ambiguous template name: " + name, cands
	}

	var exactName []hit
	for _, h := range hits {
		if h.name == name {
			exactName = append(exactName, h)
		}
	}
	if len(exactName) == 1 {
		return exactName[0].path, "", nil
	}
	if len(exactName) > 1 {
		cands := make([]string, len(exactName))
		for i, h := range exactName {
			cands[i] = h.name + " (" + disp.format(h.path) + ")"
		}
		return "", "error: ambiguous template name: " + name, cands
	}

	var prefixHits []hit
	for _, h := range hits {
		if strings.HasPrefix(h.stem, name) {
			prefixHits = append(prefixHits, h)
		}
	}
	if len(prefixHits) == 1 {
		return prefixHits[0].path, "", nil
	}
	if len(prefixHits) > 1 {
		cands := make([]string, 0, len(prefixHits))
		for _, h := range prefixHits {
			cands = append(cands, h.stem)
		}
		return "", "error: ambiguous template name: " + name, cands
	}

	return "", fmt.Sprintf("error: template not found: %s", name), nil
}
