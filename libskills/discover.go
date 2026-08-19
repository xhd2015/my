package libskills

import (
	"bufio"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// DiscoverRoots lists immediate child skills under registered roots.
// Missing or unreadable roots are returned in missing (absolute paths).
func DiscoverRoots(f *File) (skills []Skill, missing []string) {
	if f == nil {
		return nil, nil
	}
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

// Discover is roots plus pointed SKILL.md files that exist, unique by Path.
func Discover(f *File) (skills []Skill, missing []string) {
	skills, missing = DiscoverRoots(f)
	if f == nil {
		return skills, missing
	}
	seen := make(map[string]struct{}, len(skills))
	for _, s := range skills {
		seen[s.Path] = struct{}{}
	}
	names := make([]string, 0, len(f.Points))
	for name := range f.Points {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		pe := f.Points[name]
		md, ok := SkillMDValid(pe.Path)
		if !ok {
			continue
		}
		if _, dup := seen[md]; dup {
			continue
		}
		seen[md] = struct{}{}
		dir := pe.Path
		if filepath.Base(pe.Path) == "SKILL.md" {
			dir = filepath.Dir(pe.Path)
		}
		fm, _ := readFrontmatterName(md)
		skills = append(skills, Skill{
			Name:   filepath.Base(dir),
			FMName: fm,
			Dir:    dir,
			Path:   md,
		})
	}
	return skills, missing
}

func discoverUnderRoot(root string) ([]Skill, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var out []Skill
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		dirPath := filepath.Join(root, e.Name())
		skillMD := filepath.Join(dirPath, "SKILL.md")
		info, err := os.Stat(skillMD)
		if err != nil || info.IsDir() {
			continue
		}
		fmName, _ := readFrontmatterName(skillMD)
		out = append(out, Skill{
			Name:   e.Name(),
			Dir:    dirPath,
			FMName: fmName,
			Path:   skillMD,
		})
	}
	return out, nil
}

// SkillMDValid reports whether path is a skill directory (or SKILL.md) with a readable file.
func SkillMDValid(skillDir string) (skillMD string, ok bool) {
	skillMD = filepath.Join(skillDir, "SKILL.md")
	if filepath.Base(skillDir) == "SKILL.md" {
		skillMD = skillDir
	}
	info, err := os.Stat(skillMD)
	if err != nil || info.IsDir() {
		return skillMD, false
	}
	return skillMD, true
}

func readFrontmatterName(skillMD string) (string, error) {
	data, err := os.ReadFile(skillMD)
	if err != nil {
		return "", err
	}
	fm, ok := ExtractFrontmatter(string(data))
	if !ok {
		return "", nil
	}
	sc := bufio.NewScanner(strings.NewReader(fm))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "name:") {
			v := strings.TrimSpace(strings.TrimPrefix(line, "name:"))
			v = strings.Trim(v, `"'`)
			return v, nil
		}
	}
	return "", nil
}

// ExtractFrontmatter returns content between the first --- and closing ---.
func ExtractFrontmatter(content string) (string, bool) {
	s := content
	if !strings.HasPrefix(s, "---") {
		s = strings.TrimLeft(s, "\uFEFF")
		if !strings.HasPrefix(s, "---") {
			return "", false
		}
	}
	rest := s
	if strings.HasPrefix(rest, "---\n") {
		rest = rest[4:]
	} else if strings.HasPrefix(rest, "---\r\n") {
		rest = rest[5:]
	} else if rest == "---" {
		return "", false
	} else {
		return "", false
	}
	idx := strings.Index(rest, "\n---")
	if idx < 0 {
		return "", false
	}
	body := rest[:idx]
	after := rest[idx+1:]
	if !strings.HasPrefix(after, "---") {
		return "", false
	}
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
