package commands

import (
	"fmt"
	"sort"
	"strings"
	"time"
)

// List returns registered command bookmarks. Order is unspecified; call Rank for picker order.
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
	out := make([]Entry, 0, len(f.Commands))
	for _, e := range f.Commands {
		out = append(out, entryFrom(e))
	}
	return out, nil
}

func entryFrom(e CommandEntry) Entry {
	name := strings.TrimSpace(e.Note)
	if name == "" {
		name = e.Command
	}
	return Entry{
		Command:  e.Command,
		Name:     name,
		Note:     e.Note,
		UseCount: e.UseCount,
		LastUsed: e.LastUsed,
	}
}

// NormalizeCommand trims whitespace; empty is an error.
func NormalizeCommand(command string) (string, error) {
	command = strings.TrimSpace(command)
	if command == "" {
		return "", fmt.Errorf("command is required")
	}
	return command, nil
}

// Add registers a command string. Duplicate returns the existing entry and duplicate=true.
func (s *Store) Add(command, note string, noteSet bool) (entry Entry, duplicate bool, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cmd, err := NormalizeCommand(command)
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
	for i := range f.Commands {
		if f.Commands[i].Command == cmd {
			if noteSet {
				f.Commands[i].Note = note
				if err := SaveFile(dir, f); err != nil {
					return Entry{}, false, err
				}
			}
			return entryFrom(f.Commands[i]), true, nil
		}
	}
	ent := CommandEntry{
		Command: cmd,
		Note:    note,
		AddedAt: s.now().UTC().Format(time.RFC3339),
	}
	f.Commands = append(f.Commands, ent)
	if err := SaveFile(dir, f); err != nil {
		return Entry{}, false, err
	}
	return entryFrom(ent), false, nil
}

// Remove unregisters a command (drops inline usage with it).
func (s *Store) Remove(command string) (Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cmd, err := NormalizeCommand(command)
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
	for i, e := range f.Commands {
		if e.Command == cmd {
			idx = i
			break
		}
	}
	if idx < 0 {
		return Entry{}, fmt.Errorf("command not registered: %s", cmd)
	}
	removed := entryFrom(f.Commands[idx])
	f.Commands = append(f.Commands[:idx], f.Commands[idx+1:]...)
	if err := SaveFile(dir, f); err != nil {
		return Entry{}, err
	}
	return removed, nil
}

// RecordUse increments use_count on the registered entry (inline in commands.json).
func (s *Store) RecordUse(command string) (*Entry, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	cmd, err := NormalizeCommand(command)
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
	for i, e := range f.Commands {
		if e.Command == cmd {
			idx = i
			break
		}
	}
	if idx < 0 {
		return nil, fmt.Errorf("command not registered: %s", cmd)
	}
	now := s.now().UTC()
	f.Commands[idx].UseCount++
	f.Commands[idx].LastUsed = &now
	if err := SaveFile(dir, f); err != nil {
		return nil, err
	}
	out := entryFrom(f.Commands[idx])
	return &out, nil
}

// Rank sorts by use_count desc, last_used desc, name asc, command asc.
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
		return out[i].Command < out[j].Command
	})
	return out
}

// Title prefers note, else name/command.
func Title(e Entry) string {
	if s := strings.TrimSpace(e.Note); s != "" {
		return s
	}
	return e.Name
}
