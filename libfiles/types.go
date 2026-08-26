// Package libfiles lists and records use of path bookmarks registered by `my files`.
package libfiles

import (
	"sync"
	"time"
)

// File is the on-disk files.json registry (usage is inline on each entry).
type File struct {
	Paths []PathEntry `json:"paths"`
}

// PathEntry is one registered file or directory path (may not exist on disk).
type PathEntry struct {
	Path     string     `json:"path"`
	Note     string     `json:"note,omitempty"`
	AddedAt  string     `json:"added_at"`
	UseCount int        `json:"use_count,omitempty"`
	LastUsed *time.Time `json:"last_used,omitempty"`
}

// Entry is one picker / List row (live existence probed).
type Entry struct {
	Path     string     `json:"path"`
	Name     string     `json:"name"`
	Note     string     `json:"note,omitempty"`
	Exists   bool       `json:"exists"`
	IsDir    bool       `json:"is_dir,omitempty"`
	UseCount int        `json:"use_count"`
	LastUsed *time.Time `json:"last_used,omitempty"`
}

// Store reads ~/.config/my (or ConfigDir). Tests must set ConfigDir.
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
	return &File{Paths: []PathEntry{}}
}
