// Package commands lists and records use of shell command bookmarks registered by `my commands`.
package commands

import (
	"sync"
	"time"
)

// File is the on-disk commands.json registry (usage is inline on each entry).
type File struct {
	Commands []CommandEntry `json:"commands"`
}

// CommandEntry is one registered shell command string.
type CommandEntry struct {
	Command  string     `json:"command"`
	Note     string     `json:"note,omitempty"`
	AddedAt  string     `json:"added_at"`
	UseCount int        `json:"use_count,omitempty"`
	LastUsed *time.Time `json:"last_used,omitempty"`
}

// Entry is one picker / List row.
type Entry struct {
	Command  string     `json:"command"`
	Name     string     `json:"name"`
	Note     string     `json:"note,omitempty"`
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
	return &File{Commands: []CommandEntry{}}
}
