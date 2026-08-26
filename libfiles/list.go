package libfiles

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// List returns registered path bookmarks with live existence. Order is unspecified; call Rank for picker order.
func (s *Store) List() ([]Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.listLocked()
}

func (s *Store) listLocked() ([]Entry, error) {
	dir, err := s.configDir()
	if err != nil {
		return nil, err
	}
	f, err := LoadFile(dir)
	if err != nil {
		return nil, err
	}
	out := make([]Entry, 0, len(f.Paths))
	for _, e := range f.Paths {
		out = append(out, entryFrom(e))
	}
	return out, nil
}

func entryFrom(e PathEntry) Entry {
	name := strings.TrimSpace(e.Note)
	if name == "" {
		name = filepath.Base(e.Path)
		if name == "" || name == "." || name == string(filepath.Separator) {
			name = e.Path
		}
	}
	ent := Entry{
		Path:     e.Path,
		Name:     name,
		Note:     e.Note,
		UseCount: e.UseCount,
		LastUsed: e.LastUsed,
	}
	info, err := os.Stat(e.Path)
	if err == nil {
		ent.Exists = true
		ent.IsDir = info.IsDir()
	}
	return ent
}

// Add registers a path (file or dir; need not exist). Duplicate returns the existing entry and duplicate=true.
func (s *Store) Add(path, note string, noteSet bool) (entry Entry, duplicate bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	abs, err := NormalizePath(path)
	if err != nil {
		return Entry{}, false, err
	}
	dir, err := s.configDir()
	if err != nil {
		return Entry{}, false, err
	}
	f, err := LoadFile(dir)
	if err != nil {
		return Entry{}, false, err
	}
	for i := range f.Paths {
		if f.Paths[i].Path == abs {
			if noteSet {
				f.Paths[i].Note = note
				if err := SaveFile(dir, f); err != nil {
					return Entry{}, false, err
				}
			}
			return entryFrom(f.Paths[i]), true, nil
		}
	}
	ent := PathEntry{
		Path:    abs,
		Note:    note,
		AddedAt: s.now().UTC().Format(time.RFC3339),
	}
	f.Paths = append(f.Paths, ent)
	if err := SaveFile(dir, f); err != nil {
		return Entry{}, false, err
	}
	return entryFrom(ent), false, nil
}

// Remove unregisters a path (drops inline usage with it).
func (s *Store) Remove(path string) (Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	abs, err := NormalizePath(path)
	if err != nil {
		return Entry{}, err
	}
	dir, err := s.configDir()
	if err != nil {
		return Entry{}, err
	}
	f, err := LoadFile(dir)
	if err != nil {
		return Entry{}, err
	}
	idx := -1
	for i, e := range f.Paths {
		if e.Path == abs {
			idx = i
			break
		}
	}
	if idx < 0 {
		return Entry{}, fmt.Errorf("path not registered: %s", abs)
	}
	removed := entryFrom(f.Paths[idx])
	f.Paths = append(f.Paths[:idx], f.Paths[idx+1:]...)
	if err := SaveFile(dir, f); err != nil {
		return Entry{}, err
	}
	return removed, nil
}

// Move relocates a registered path in place (keeps note and usage).
func (s *Store) Move(oldPath, newPath string) (Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	oldAbs, err := NormalizePath(oldPath)
	if err != nil {
		return Entry{}, err
	}
	newAbs, err := NormalizePath(newPath)
	if err != nil {
		return Entry{}, err
	}
	if oldAbs == newAbs {
		dir, err := s.configDir()
		if err != nil {
			return Entry{}, err
		}
		f, err := LoadFile(dir)
		if err != nil {
			return Entry{}, err
		}
		for _, e := range f.Paths {
			if e.Path == oldAbs {
				return entryFrom(e), nil
			}
		}
		return Entry{}, fmt.Errorf("path not registered: %s", oldAbs)
	}

	dir, err := s.configDir()
	if err != nil {
		return Entry{}, err
	}
	f, err := LoadFile(dir)
	if err != nil {
		return Entry{}, err
	}
	srcIdx := -1
	for i, e := range f.Paths {
		if e.Path == oldAbs {
			srcIdx = i
		}
		if e.Path == newAbs {
			return Entry{}, fmt.Errorf("destination already registered: %s", newAbs)
		}
	}
	if srcIdx < 0 {
		return Entry{}, fmt.Errorf("path not registered: %s", oldAbs)
	}
	f.Paths[srcIdx].Path = newAbs
	if err := SaveFile(dir, f); err != nil {
		return Entry{}, err
	}
	return entryFrom(f.Paths[srcIdx]), nil
}

// RecordUse increments use_count on the registered entry (inline in files.json).
func (s *Store) RecordUse(path string) (*Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	abs, err := NormalizePath(path)
	if err != nil {
		return nil, err
	}
	dir, err := s.configDir()
	if err != nil {
		return nil, err
	}
	f, err := LoadFile(dir)
	if err != nil {
		return nil, err
	}
	idx := -1
	for i, e := range f.Paths {
		if e.Path == abs {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, fmt.Errorf("path not registered: %s", abs)
	}
	now := s.now().UTC()
	f.Paths[idx].UseCount++
	f.Paths[idx].LastUsed = &now
	if err := SaveFile(dir, f); err != nil {
		return nil, err
	}
	out := entryFrom(f.Paths[idx])
	return &out, nil
}

// NormalizePath expands ~ and resolves to an absolute path (does not require existence).
func NormalizePath(path string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", fmt.Errorf("path is required")
	}
	if strings.HasPrefix(path, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		if path == "~" {
			path = home
		} else if strings.HasPrefix(path, "~/") {
			path = filepath.Join(home, path[2:])
		}
	}
	if !filepath.IsAbs(path) {
		cwd, err := os.Getwd()
		if err != nil {
			return "", err
		}
		path = filepath.Join(cwd, path)
	}
	return filepath.Abs(path)
}

// Rank sorts by use_count desc, last_used desc, name asc.
func Rank(entries []Entry) []Entry {
	out := make([]Entry, len(entries))
	copy(out, entries)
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

// Title prefers note, else basename/name.
func Title(e Entry) string {
	if s := strings.TrimSpace(e.Note); s != "" {
		return s
	}
	return e.Name
}
