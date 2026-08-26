package libfiles

import (
	"encoding/json"
	"os"
	"path/filepath"
)

const filesJSONName = "files.json"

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

func filesJSONPath(configDir string) string {
	return filepath.Join(configDir, filesJSONName)
}

// LoadFile reads files.json. Missing or empty file is an empty registry.
func LoadFile(configDir string) (*File, error) {
	data, err := os.ReadFile(filesJSONPath(configDir))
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
	if f.Paths == nil {
		f.Paths = []PathEntry{}
	}
	return &f, nil
}

// SaveFile writes files.json.
func SaveFile(configDir string, f *File) error {
	if f == nil {
		f = emptyFile()
	}
	if f.Paths == nil {
		f.Paths = []PathEntry{}
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filesJSONPath(configDir), data, 0o644)
}
