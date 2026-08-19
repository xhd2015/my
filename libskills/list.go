package libskills

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// List discovers skills and joins usage. Order is unspecified; call Rank for picker order.
func (s *Store) List() ([]Skill, []string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.listLocked()
}

func (s *Store) listLocked() ([]Skill, []string, error) {
	dir, err := s.configDir()
	if err != nil {
		return nil, nil, err
	}
	f, err := LoadFile(dir)
	if err != nil {
		return nil, nil, err
	}
	skills, missing := Discover(f)
	applyUsage(skills, loadUsage(dir))
	return skills, missing, nil
}

// RecordUse increments the usage count for an absolute SKILL.md path (or skill dir).
// Unknown paths return an error and do not write.
func (s *Store) RecordUse(skillMD string) (*Skill, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	abs, err := normalizeSkillMD(skillMD)
	if err != nil {
		return nil, err
	}
	skills, _, err := s.listLocked()
	if err != nil {
		return nil, err
	}
	var found *Skill
	for i := range skills {
		if skills[i].Path == abs {
			found = &skills[i]
			break
		}
	}
	if found == nil {
		return nil, fmt.Errorf("skill not found: %s", abs)
	}

	dir, err := s.configDir()
	if err != nil {
		return nil, err
	}
	u := loadUsage(dir)
	ent := u.Uses[abs]
	ent.Count++
	ent.LastUsed = s.now().UTC()
	u.Uses[abs] = ent
	if err := saveUsage(dir, u); err != nil {
		return nil, err
	}

	out := *found
	out.UseCount = ent.Count
	t := ent.LastUsed
	out.LastUsed = &t
	return &out, nil
}

func normalizeSkillMD(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "" {
		return "", fmt.Errorf("path is required")
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(abs)
	if err == nil && info.IsDir() {
		abs = filepath.Join(abs, "SKILL.md")
	}
	return abs, nil
}

// Rank sorts by use_count desc, last_used desc, name asc.
func Rank(skills []Skill) []Skill {
	out := make([]Skill, len(skills))
	copy(out, skills)
	sort.SliceStable(out, func(i, j int) bool {
		if out[i].UseCount != out[j].UseCount {
			return out[i].UseCount > out[j].UseCount
		}
		ti, tj := time.Time{}, time.Time{}
		if out[i].LastUsed != nil {
			ti = *out[i].LastUsed
		}
		if out[j].LastUsed != nil {
			tj = *out[j].LastUsed
		}
		if !ti.Equal(tj) {
			return ti.After(tj)
		}
		if out[i].Name != out[j].Name {
			return out[i].Name < out[j].Name
		}
		return out[i].Path < out[j].Path
	})
	return out
}
