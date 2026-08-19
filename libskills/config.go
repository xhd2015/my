package libskills

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const (
	skillsJSONName = "skills.json"
	usageJSONName  = "skills-usage.json"
)

// DefaultConfigDir is $MY_CONFIG_DIR, else ~/.config/my.
func DefaultConfigDir() (string, error) {
	if dir := os.Getenv("MY_CONFIG_DIR"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "my"), nil
}

func (s *Store) configDir() (string, error) {
	if s != nil && s.ConfigDir != "" {
		return s.ConfigDir, nil
	}
	return DefaultConfigDir()
}

func skillsJSONPath(configDir string) string {
	return filepath.Join(configDir, skillsJSONName)
}

func usageJSONPath(configDir string) string {
	return filepath.Join(configDir, usageJSONName)
}

// LoadFile reads skills.json. Missing or empty file is an empty registry.
func LoadFile(configDir string) (*File, error) {
	data, err := os.ReadFile(skillsJSONPath(configDir))
	if err != nil {
		if os.IsNotExist(err) {
			return emptyFile(), nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return emptyFile(), nil
	}
	var f File
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	if f.SkillDirs == nil {
		f.SkillDirs = []SkillDirEntry{}
	}
	if f.Points == nil {
		f.Points = map[string]PointEntry{}
	}
	return &f, nil
}

// SaveFile writes skills.json.
func SaveFile(configDir string, f *File) error {
	if f == nil {
		f = emptyFile()
	}
	if f.SkillDirs == nil {
		f.SkillDirs = []SkillDirEntry{}
	}
	if f.Points == nil {
		f.Points = map[string]PointEntry{}
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(skillsJSONPath(configDir), data, 0o644)
}
