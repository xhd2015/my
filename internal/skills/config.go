package skills

import (
	"encoding/json"
	"os"
	"path/filepath"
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

func resolveConfigDir(opts Options) (string, error) {
	if opts.ConfigDir != "" {
		return opts.ConfigDir, nil
	}
	if dir := os.Getenv("MY_CONFIG_DIR"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "my"), nil
}

func skillsJSONPath(configDir string) string {
	return filepath.Join(configDir, "skills.json")
}

func loadConfig(configDir string) (*File, error) {
	path := skillsJSONPath(configDir)
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return &File{
				SkillDirs: []SkillDirEntry{},
				Points:    map[string]PointEntry{},
			}, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return &File{
			SkillDirs: []SkillDirEntry{},
			Points:    map[string]PointEntry{},
		}, nil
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

func saveConfig(configDir string, f *File) error {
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
