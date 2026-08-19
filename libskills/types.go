// Package libskills lists and records use of skills registered by `my skills`.
package libskills

import (
	"sync"
	"time"
)

// File is the on-disk skills.json registry.
type File struct {
	SkillDirs []SkillDirEntry       `json:"skill_dirs"`
	Points    map[string]PointEntry `json:"points"`
}

// SkillDirEntry is a registered skill root directory.
type SkillDirEntry struct {
	Path    string `json:"path"`
	Note    string `json:"note,omitempty"`
	AddedAt string `json:"added_at"`
}

// PointEntry maps a stable name to a skill directory path.
type PointEntry struct {
	Path    string `json:"path"`
	AddedAt string `json:"added_at"`
}

// Skill is one discovered SKILL.md (picker / List).
type Skill struct {
	Name     string     `json:"name"`
	FMName   string     `json:"fm_name,omitempty"`
	Dir      string     `json:"dir"`
	Path     string     `json:"path"`
	UseCount int        `json:"use_count"`
	LastUsed *time.Time `json:"last_used,omitempty"`
}

// Store reads ~/.config/my (or ConfigDir) and the companion usage file.
// Tests must set ConfigDir; empty ConfigDir uses DefaultConfigDir (HOME / MY_CONFIG_DIR).
type Store struct {
	ConfigDir string
	Now       func() time.Time

	mu sync.Mutex
}

func (s *Store) now() time.Time {
	if s != nil && s.Now != nil {
		return s.Now()
	}
	return time.Now().UTC()
}

func emptyFile() *File {
	return &File{
		SkillDirs: []SkillDirEntry{},
		Points:    map[string]PointEntry{},
	}
}
