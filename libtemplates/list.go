package libtemplates

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// List discovers templates and joins usage. Order is unspecified; call Rank for picker order.
func (s *Store) List() ([]Template, []string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.listLocked()
}

func (s *Store) listLocked() ([]Template, []string, error) {
	dir, err := s.configDir()
	if err != nil {
		return nil, nil, err
	}
	f, err := LoadFile(dir)
	if err != nil {
		return nil, nil, err
	}
	templates, missing := Discover(f)
	applyUsage(templates, loadUsage(dir))
	return templates, missing, nil
}

// RecordUse increments the usage count for an absolute template .md path.
// Unknown paths return an error and do not write.
func (s *Store) RecordUse(templateMD string) (*Template, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	abs, err := normalizeTemplatePath(templateMD)
	if err != nil {
		return nil, err
	}
	templates, _, err := s.listLocked()
	if err != nil {
		return nil, err
	}
	var found *Template
	for i := range templates {
		if templates[i].Path == abs {
			found = &templates[i]
			break
		}
	}
	if found == nil {
		return nil, fmt.Errorf("template not found: %s", abs)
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

func normalizeTemplatePath(p string) (string, error) {
	p = strings.TrimSpace(p)
	if p == "" {
		return "", fmt.Errorf("path is required")
	}
	return filepath.Abs(p)
}

// Rank sorts by use_count desc, last_used desc, name asc.
func Rank(templates []Template) []Template {
	out := make([]Template, len(templates))
	copy(out, templates)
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

// Title prefers frontmatter name, else stem/name.
func Title(t Template) string {
	if s := strings.TrimSpace(t.FMName); s != "" {
		return s
	}
	return t.Name
}
