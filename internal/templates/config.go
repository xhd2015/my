package templates

import libtemplates "github.com/xhd2015/my/lib/templates"

// File is the on-disk templates.json registry.
type File = libtemplates.File

// TemplateDirEntry is a registered template root directory.
type TemplateDirEntry = libtemplates.TemplateDirEntry

func resolveConfigDir(opts Options) (string, error) {
	if opts.ConfigDir != "" {
		return opts.ConfigDir, nil
	}
	return libtemplates.DefaultConfigDir()
}

func loadConfig(configDir string) (*File, error) {
	return libtemplates.LoadFile(configDir)
}

func saveConfig(configDir string, f *File) error {
	return libtemplates.SaveFile(configDir, f)
}
