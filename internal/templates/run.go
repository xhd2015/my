package templates

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// Options configures an in-process templates.Run invocation.
type Options struct {
	ConfigDir  string
	Stdout     io.Writer
	Stderr     io.Writer
	DisplayEnv []string

	StdinIsTTY  *bool
	StdoutIsTTY *bool
	LookPath    func(name string) (string, error)
	RunFZF      func(bin string, lines []string) (selected string, code int, err error)
}

// Run executes `my templates` with args (tokens after the "templates" subcommand).
func Run(args []string, opts Options) int {
	stdout := opts.Stdout
	if stdout == nil {
		stdout = os.Stdout
	}
	stderr := opts.Stderr
	if stderr == nil {
		stderr = os.Stderr
	}

	if wantsHelp(args) {
		printHelp(stdout)
		return 0
	}

	var (
		list      bool
		listDirs  bool
		addDir    string
		addDirSet bool
		removeDir string
		removeSet bool
		note      string
		noteSet   bool
		name      string
		expandEnv bool
		fzf       bool
	)

	i := 0
	for i < len(args) {
		a := args[i]
		switch {
		case a == "--list":
			list = true
			i++
		case a == "--list-dirs":
			listDirs = true
			i++
		case a == "--add-dir":
			addDirSet = true
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				fmt.Fprintln(stderr, "error: --add-dir requires a directory argument")
				return 1
			}
			addDir = args[i+1]
			i += 2
		case strings.HasPrefix(a, "--add-dir="):
			addDirSet = true
			addDir = strings.TrimPrefix(a, "--add-dir=")
			if addDir == "" {
				fmt.Fprintln(stderr, "error: --add-dir requires a directory argument")
				return 1
			}
			i++
		case a == "--remove-dir":
			removeSet = true
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				fmt.Fprintln(stderr, "error: --remove-dir requires a directory argument")
				return 1
			}
			removeDir = args[i+1]
			i += 2
		case strings.HasPrefix(a, "--remove-dir="):
			removeSet = true
			removeDir = strings.TrimPrefix(a, "--remove-dir=")
			if removeDir == "" {
				fmt.Fprintln(stderr, "error: --remove-dir requires a directory argument")
				return 1
			}
			i++
		case a == "--note":
			noteSet = true
			if i+1 >= len(args) {
				fmt.Fprintln(stderr, "error: --note requires a value")
				return 1
			}
			note = args[i+1]
			i += 2
		case strings.HasPrefix(a, "--note="):
			noteSet = true
			note = strings.TrimPrefix(a, "--note=")
			i++
		case a == "--expand-env":
			expandEnv = true
			i++
		case a == "--fzf":
			fzf = true
			i++
		case a == "-h" || a == "--help":
			printHelp(stdout)
			return 0
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(stderr, "error: unknown flag: %s\n", a)
			return 1
		default:
			if name != "" {
				fmt.Fprintf(stderr, "error: unexpected argument: %s\n", a)
				return 1
			}
			name = a
			i++
		}
	}

	if noteSet && !addDirSet {
		fmt.Fprintln(stderr, "error: --note is only valid with --add-dir")
		return 1
	}

	rootCount := 0
	if list {
		rootCount++
	}
	if listDirs {
		rootCount++
	}
	if addDirSet {
		rootCount++
	}
	if removeSet {
		rootCount++
	}
	if rootCount > 1 {
		fmt.Fprintln(stderr, "error: --list, --list-dirs, --add-dir, and --remove-dir are mutually exclusive")
		return 1
	}
	if rootCount > 0 && name != "" {
		fmt.Fprintln(stderr, "error: root flags cannot be combined with a template name")
		return 1
	}

	if fzf {
		if listDirs || addDirSet || removeSet {
			fmt.Fprintln(stderr, "error: --fzf cannot be combined with --list-dirs, --add-dir, or --remove-dir")
			return 1
		}
		if name != "" {
			fmt.Fprintln(stderr, "error: --fzf cannot be combined with a template name")
			return 1
		}
	}

	configDir, err := resolveConfigDir(opts)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	f, err := loadConfig(configDir)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	disp := newPathDisplay(expandEnv, opts.DisplayEnv)

	switch {
	case fzf:
		return runListFZF(stdout, stderr, f, disp, opts)
	case list:
		return runList(stdout, stderr, f, disp)
	case listDirs:
		return runListDirs(stdout, f, disp)
	case addDirSet:
		return runAddDir(stdout, stderr, configDir, f, addDir, note, noteSet, disp)
	case removeSet:
		return runRemoveDir(stdout, stderr, configDir, f, removeDir, disp)
	case name != "":
		return runShow(stdout, stderr, f, name, disp)
	default:
		return runList(stdout, stderr, f, disp)
	}
}

func wantsHelp(args []string) bool {
	for _, a := range args {
		if a == "-h" || a == "--help" {
			return true
		}
	}
	return false
}

func runAddDir(stdout, stderr io.Writer, configDir string, f *File, dir, note string, noteSet bool, disp pathDisplay) int {
	abs, err := resolvePath(dir)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	info, err := os.Stat(abs)
	if err != nil {
		if os.IsNotExist(err) {
			fmt.Fprintf(stderr, "error: path not found: %s\n", disp.format(abs))
			return 1
		}
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if !info.IsDir() {
		fmt.Fprintf(stderr, "error: path is not a directory: %s\n", disp.format(abs))
		return 1
	}

	for i := range f.TemplateDirs {
		if f.TemplateDirs[i].Path == abs {
			if noteSet {
				f.TemplateDirs[i].Note = note
				if err := saveConfig(configDir, f); err != nil {
					fmt.Fprintf(stderr, "error: %v\n", err)
					return 1
				}
			}
			fmt.Fprintf(stderr, "warning: template dir already registered: %s\n", disp.format(abs))
			return 0
		}
	}

	f.TemplateDirs = append(f.TemplateDirs, TemplateDirEntry{
		Path:    abs,
		Note:    note,
		AddedAt: time.Now().Format(time.RFC3339),
	})
	if err := saveConfig(configDir, f); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "added template dir: %s\n", disp.format(abs))
	return 0
}

func runRemoveDir(stdout, stderr io.Writer, configDir string, f *File, dir string, disp pathDisplay) int {
	abs, err := resolvePath(dir)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	idx := -1
	for i, e := range f.TemplateDirs {
		if e.Path == abs {
			idx = i
			break
		}
	}
	if idx < 0 {
		fmt.Fprintf(stderr, "error: template dir not registered: %s\n", disp.format(abs))
		return 1
	}
	f.TemplateDirs = append(f.TemplateDirs[:idx], f.TemplateDirs[idx+1:]...)
	if err := saveConfig(configDir, f); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "removed template dir: %s\n", disp.format(abs))
	return 0
}
