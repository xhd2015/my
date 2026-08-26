// Package libtemplates lists and records use of prompt templates registered by `my templates`.
package libtemplates

import (
	"sync"
	"time"
)

// File is the on-disk templates.json registry.
type File struct {
	TemplateDirs []TemplateDirEntry `json:"template_dirs"`
}

// TemplateDirEntry is a registered template root directory.
type TemplateDirEntry struct {
	Path    string `json:"path"`
	Note    string `json:"note,omitempty"`
	AddedAt string `json:"added_at"`
}

// Template is one discovered .md file (picker / List).
type Template struct {
	Name        string     `json:"name"`
	FMName      string     `json:"fm_name,omitempty"`
	Description string     `json:"description,omitempty"`
	Tags        []string   `json:"tags,omitempty"`
	Path        string     `json:"path"`
	Body        string     `json:"body"`
	UseCount    int        `json:"use_count"`
	LastUsed    *time.Time `json:"last_used,omitempty"`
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
		TemplateDirs: []TemplateDirEntry{},
	}
}
