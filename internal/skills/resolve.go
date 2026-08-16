package skills

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// discoveredSkill is one skill found under a registered root.
type discoveredSkill struct {
	Name    string // directory basename
	Path    string // absolute skill directory
	FMName  string // frontmatter name: if present
	SkillMD string // absolute path to SKILL.md
}

// discoverUnderRoot lists immediate children that contain SKILL.md.
func discoverUnderRoot(root string) ([]discoveredSkill, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var out []discoveredSkill
	for _, e := range entries {
		if !e.IsDir() {
			// also follow? no — only immediate child dirs
			continue
		}
		// skip non-directory types that might be symlinks to dirs: IsDir handles that
		dirPath := filepath.Join(root, e.Name())
		skillMD := filepath.Join(dirPath, "SKILL.md")
		info, err := os.Stat(skillMD)
		if err != nil || info.IsDir() {
			continue
		}
		fmName, _ := readFrontmatterName(skillMD)
		out = append(out, discoveredSkill{
			Name:    e.Name(),
			Path:    dirPath,
			FMName:  fmName,
			SkillMD: skillMD,
		})
	}
	return out, nil
}

// discoverAll scans all skill roots; missing roots yield a warning path list.
func discoverAll(f *File, stderr interface{ Write([]byte) (int, error) }) (skills []discoveredSkill, missing []string) {
	for _, d := range f.SkillDirs {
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
		skills = append(skills, found...)
	}
	return skills, missing
}

// readFrontmatterName extracts the YAML frontmatter `name:` value if present.
func readFrontmatterName(skillMD string) (string, error) {
	data, err := os.ReadFile(skillMD)
	if err != nil {
		return "", err
	}
	fm, ok := extractFrontmatter(string(data))
	if !ok {
		return "", nil
	}
	sc := bufio.NewScanner(strings.NewReader(fm))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "name:") {
			v := strings.TrimSpace(strings.TrimPrefix(line, "name:"))
			// strip optional quotes
			v = strings.Trim(v, `"'`)
			return v, nil
		}
	}
	return "", nil
}

// extractFrontmatter returns content between first --- and closing ---.
func extractFrontmatter(content string) (string, bool) {
	// Normalize line endings for parsing
	s := content
	if !strings.HasPrefix(s, "---") {
		// allow leading BOM/whitespace? keep strict for leading ---
		s = strings.TrimLeft(s, "\uFEFF")
		if !strings.HasPrefix(s, "---") {
			return "", false
		}
	}
	// after opening ---
	rest := s
	if strings.HasPrefix(rest, "---\n") {
		rest = rest[4:]
	} else if strings.HasPrefix(rest, "---\r\n") {
		rest = rest[5:]
	} else if rest == "---" {
		return "", false
	} else {
		// "---" followed by something else on same line — not standard frontmatter
		return "", false
	}
	// find closing ---
	idx := strings.Index(rest, "\n---")
	if idx < 0 {
		return "", false
	}
	body := rest[:idx]
	// ensure closing is a line of ---
	after := rest[idx+1:] // starts with ---
	if !strings.HasPrefix(after, "---") {
		return "", false
	}
	// closing --- must be alone on the line (--- or ---\n)
	endLine := after
	if nl := strings.IndexByte(endLine, '\n'); nl >= 0 {
		endLine = endLine[:nl]
	}
	endLine = strings.TrimRight(endLine, "\r")
	if endLine != "---" {
		return "", false
	}
	return body, true
}

// skillMDValid reports whether path is a skill directory with readable SKILL.md.
func skillMDValid(skillDir string) (skillMD string, ok bool) {
	skillMD = filepath.Join(skillDir, "SKILL.md")
	info, err := os.Stat(skillMD)
	if err != nil || info.IsDir() {
		return skillMD, false
	}
	return skillMD, true
}

// resolveName resolves a skill name per locked order:
// 1. Exact points key
// 2. Scan: exact basename, exact frontmatter name, unique basename prefix
func resolveName(name string, f *File, stderr interface {
	Write([]byte) (int, error)
}, disp pathDisplay) (skillDir string, skillMD string, errMsg string, ambiguous []string) {
	// 1. Exact points key
	if pe, ok := f.Points[name]; ok {
		md, valid := skillMDValid(pe.Path)
		if !valid {
			return "", "", "error: pointed skill missing or invalid", nil
		}
		return pe.Path, md, "", nil
	}

	// Discover from roots
	found, missing := discoverAll(f, stderr)
	_ = missing // show does not warn about missing roots for resolve; list does

	// exact basename
	var exactBase []discoveredSkill
	for _, s := range found {
		if s.Name == name {
			exactBase = append(exactBase, s)
		}
	}
	if len(exactBase) == 1 {
		return exactBase[0].Path, exactBase[0].SkillMD, "", nil
	}
	if len(exactBase) > 1 {
		cands := make([]string, len(exactBase))
		for i, s := range exactBase {
			cands[i] = s.Name + " (" + disp.format(s.Path) + ")"
		}
		return "", "", "error: ambiguous skill name: " + name, cands
	}

	// exact frontmatter name
	var exactFM []discoveredSkill
	for _, s := range found {
		if s.FMName != "" && s.FMName == name {
			exactFM = append(exactFM, s)
		}
	}
	if len(exactFM) == 1 {
		return exactFM[0].Path, exactFM[0].SkillMD, "", nil
	}
	if len(exactFM) > 1 {
		cands := make([]string, len(exactFM))
		for i, s := range exactFM {
			cands[i] = s.Name + " (" + disp.format(s.Path) + ")"
		}
		return "", "", "error: ambiguous skill name: " + name, cands
	}

	// unique basename prefix
	var prefixHits []discoveredSkill
	for _, s := range found {
		if strings.HasPrefix(s.Name, name) {
			prefixHits = append(prefixHits, s)
		}
	}
	if len(prefixHits) == 1 {
		return prefixHits[0].Path, prefixHits[0].SkillMD, "", nil
	}
	if len(prefixHits) > 1 {
		cands := make([]string, 0, len(prefixHits))
		for _, s := range prefixHits {
			cands = append(cands, s.Name)
		}
		return "", "", "error: ambiguous skill name: " + name, cands
	}

	return "", "", fmt.Sprintf("error: skill not found: %s", name), nil
}
