package skills

import (
	"fmt"
	"strings"

	libskills "github.com/xhd2015/my/lib/skills"
)

// discoveredSkill is one skill found under a registered root.
type discoveredSkill struct {
	Name    string // directory basename
	Path    string // absolute skill directory
	FMName  string // frontmatter name: if present
	SkillMD string // absolute path to SKILL.md
}

// discoverAll scans all skill roots; missing roots yield a warning path list.
func discoverAll(f *File, stderr interface{ Write([]byte) (int, error) }) (skills []discoveredSkill, missing []string) {
	_ = stderr
	found, missing := libskills.DiscoverRoots(f)
	skills = make([]discoveredSkill, len(found))
	for i, s := range found {
		skills[i] = discoveredSkill{
			Name:    s.Name,
			Path:    s.Dir,
			FMName:  s.FMName,
			SkillMD: s.Path,
		}
	}
	return skills, missing
}

func extractFrontmatter(content string) (string, bool) {
	return libskills.ExtractFrontmatter(content)
}

func skillMDValid(skillDir string) (skillMD string, ok bool) {
	return libskills.SkillMDValid(skillDir)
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
