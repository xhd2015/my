package libtemplates

import (
	"bufio"
	"os"
	"path/filepath"
	"strings"
)

// Discover lists .md templates under registered roots.
// Missing or unreadable roots are returned in missing (absolute paths).
func Discover(f *File) (templates []Template, missing []string) {
	if f == nil {
		return nil, nil
	}
	seen := map[string]struct{}{}
	for _, d := range f.TemplateDirs {
		info, err := os.Stat(d.Path)
		if err != nil || !info.IsDir() {
			missing = append(missing, d.Path)
			continue
		}
		found, err := discoverUnderRoot(d.Path)
		if err != nil {
			missing = append(missing, d.Path)
			continue
		}
		for _, t := range found {
			if _, dup := seen[t.Path]; dup {
				continue
			}
			seen[t.Path] = struct{}{}
			templates = append(templates, t)
		}
	}
	return templates, missing
}

func discoverUnderRoot(root string) ([]Template, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var out []Template
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		if !strings.HasSuffix(strings.ToLower(name), ".md") {
			continue
		}
		path := filepath.Join(root, name)
		info, err := os.Stat(path)
		if err != nil || info.IsDir() {
			continue
		}
		t, err := parseTemplateFile(path)
		if err != nil {
			continue
		}
		out = append(out, t)
	}
	return out, nil
}

// parseTemplateFile reads one template markdown file.
func parseTemplateFile(path string) (Template, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Template{}, err
	}
	stem := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	content := string(data)
	fm, body, hasFM := splitFrontmatter(content)
	t := Template{
		Name: stem,
		Path: path,
		Body: strings.TrimRight(body, "\r\n"),
	}
	if hasFM {
		meta := parseFrontmatterMeta(fm)
		if meta.Name != "" {
			t.FMName = meta.Name
			t.Name = meta.Name
		}
		t.Description = meta.Description
		t.Tags = meta.Tags
	}
	return t, nil
}

type frontmatterMeta struct {
	Name        string
	Description string
	Tags        []string
}

func parseFrontmatterMeta(fm string) frontmatterMeta {
	var meta frontmatterMeta
	sc := bufio.NewScanner(strings.NewReader(fm))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		switch {
		case strings.HasPrefix(line, "name:"):
			meta.Name = unquoteYAML(strings.TrimSpace(strings.TrimPrefix(line, "name:")))
		case strings.HasPrefix(line, "description:"):
			meta.Description = unquoteYAML(strings.TrimSpace(strings.TrimPrefix(line, "description:")))
		case strings.HasPrefix(line, "tags:"):
			rest := strings.TrimSpace(strings.TrimPrefix(line, "tags:"))
			meta.Tags = parseTags(rest)
		}
	}
	return meta
}

func unquoteYAML(v string) string {
	return strings.Trim(v, `"'`)
}

func parseTags(rest string) []string {
	rest = strings.TrimSpace(rest)
	if rest == "" {
		return nil
	}
	// [a, b] or a, b
	rest = strings.TrimPrefix(rest, "[")
	rest = strings.TrimSuffix(rest, "]")
	parts := strings.Split(rest, ",")
	var out []string
	for _, p := range parts {
		p = unquoteYAML(strings.TrimSpace(p))
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// splitFrontmatter returns YAML block, body after closing ---, and whether FM was present.
func splitFrontmatter(content string) (fm, body string, ok bool) {
	s := content
	if !strings.HasPrefix(s, "---") {
		s = strings.TrimLeft(s, "\uFEFF")
		if !strings.HasPrefix(s, "---") {
			return "", content, false
		}
	}
	rest := s
	if strings.HasPrefix(rest, "---\n") {
		rest = rest[4:]
	} else if strings.HasPrefix(rest, "---\r\n") {
		rest = rest[5:]
	} else {
		return "", content, false
	}
	idx := strings.Index(rest, "\n---")
	if idx < 0 {
		return "", content, false
	}
	fm = rest[:idx]
	after := rest[idx+1:]
	if !strings.HasPrefix(after, "---") {
		return "", content, false
	}
	endLine := after
	if nl := strings.IndexByte(endLine, '\n'); nl >= 0 {
		body = after[nl+1:]
		endLine = endLine[:nl]
	} else {
		body = ""
	}
	endLine = strings.TrimRight(endLine, "\r")
	if endLine != "---" {
		return "", content, false
	}
	return fm, body, true
}

// ExtractFrontmatter returns content between the first --- and closing ---.
func ExtractFrontmatter(content string) (string, bool) {
	fm, _, ok := splitFrontmatter(content)
	return fm, ok
}
