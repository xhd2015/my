package libskills

import (
	"encoding/json"
	"os"
	"time"
)

type usageFile struct {
	Uses map[string]UseEntry `json:"uses"`
}

// UseEntry is one skill's picker usage, keyed by absolute SKILL.md path.
type UseEntry struct {
	Count    int       `json:"count"`
	LastUsed time.Time `json:"last_used"`
}

func emptyUsage() *usageFile {
	return &usageFile{Uses: map[string]UseEntry{}}
}

func loadUsage(configDir string) *usageFile {
	data, err := os.ReadFile(usageJSONPath(configDir))
	if err != nil || len(data) == 0 {
		return emptyUsage()
	}
	var u usageFile
	if err := json.Unmarshal(data, &u); err != nil {
		return emptyUsage()
	}
	if u.Uses == nil {
		u.Uses = map[string]UseEntry{}
	}
	return &u
}

func saveUsage(configDir string, u *usageFile) error {
	if u == nil {
		u = emptyUsage()
	}
	if u.Uses == nil {
		u.Uses = map[string]UseEntry{}
	}
	data, err := json.MarshalIndent(u, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(usageJSONPath(configDir), data, 0o644)
}

func applyUsage(skills []Skill, u *usageFile) {
	if u == nil {
		return
	}
	for i := range skills {
		ent, ok := u.Uses[skills[i].Path]
		if !ok || ent.Count <= 0 {
			continue
		}
		skills[i].UseCount = ent.Count
		t := ent.LastUsed
		skills[i].LastUsed = &t
	}
}
