package skills

import libskills "github.com/xhd2015/my/lib/skills"

// File is the on-disk skills.json registry.
type File = libskills.File

// SkillDirEntry is a registered skill root directory.
type SkillDirEntry = libskills.SkillDirEntry

// PointEntry maps a stable name to a skill directory path.
type PointEntry = libskills.PointEntry

func resolveConfigDir(opts Options) (string, error) {
	if opts.ConfigDir != "" {
		return opts.ConfigDir, nil
	}
	return libskills.DefaultConfigDir()
}

func loadConfig(configDir string) (*File, error) {
	return libskills.LoadFile(configDir)
}

func saveConfig(configDir string, f *File) error {
	return libskills.SaveFile(configDir, f)
}
