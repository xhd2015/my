package skills

import (
	"fmt"
	"io"
	"os"
	"strings"
	"time"
)

// Options configures an in-process skills.Run invocation.
// When ConfigDir is set, it is used exclusively (no env/chdir for isolation).
// DisplayEnv: nil → ShortEnv(os.Environ); non-nil (including empty) → ShortEnvFrom.
// HomeDir: empty → os.UserHomeDir for bash rc resolve only (never Setenv/Chdir).
type Options struct {
	ConfigDir  string
	HomeDir    string    // injectable $HOME for --fzf --bash-integration; empty uses UserHomeDir
	Stdout     io.Writer // default os.Stdout if nil
	Stderr     io.Writer // default os.Stderr if nil
	DisplayEnv []string  // injectable KEY=value for path display; nil uses process environ

	// --fzf injectors (nil = production).
	StdinIsTTY  *bool
	StdoutIsTTY *bool
	LookPath    func(name string) (string, error)
	RunFZF      func(bin string, lines []string) (selected string, code int, err error)
}

// Run executes `my skills` with args (tokens after the "skills" subcommand).
// Returns a process-style exit code.
func Run(args []string, opts Options) int {
	stdout := opts.Stdout
	if stdout == nil {
		stdout = os.Stdout
	}
	stderr := opts.Stderr
	if stderr == nil {
		stderr = os.Stderr
	}

	// Help only via -h/--help. Bare `my skills` (no args) lists skills, same as --list.
	if wantsHelp(args) {
		printHelp(stdout)
		return 0
	}

	// Manual parse for mutual exclusion clarity.
	var (
		list            bool
		listDirs        bool
		addDir          string
		addDirSet       bool
		removeDir       string
		removeSet       bool
		note            string
		noteSet         bool
		name            string
		header          bool
		pointTo         string
		pointSet        bool
		unpoint         bool
		expandEnv       bool
		fzf             bool
		bashIntegration bool
		link            bool
		linkPath        string
		dryRun          bool
		colorFlag       bool
		noColorFlag     bool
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
		case a == "--header":
			header = true
			i++
		case a == "--expand-env":
			// Global display option; valid with --list, --list-dirs, <name>, --header, --fzf.
			expandEnv = true
			i++
		case a == "--fzf":
			fzf = true
			i++
		case a == "--bash-integration":
			bashIntegration = true
			i++
		case a == "--dry-run":
			dryRun = true
			i++
		case a == "--color":
			colorFlag = true
			i++
		case a == "--no-color":
			noColorFlag = true
			i++
		case a == "--point-to":
			pointSet = true
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				fmt.Fprintln(stderr, "error: --point-to requires a path argument")
				return 1
			}
			pointTo = args[i+1]
			i += 2
		case strings.HasPrefix(a, "--point-to="):
			pointSet = true
			pointTo = strings.TrimPrefix(a, "--point-to=")
			if pointTo == "" {
				fmt.Fprintln(stderr, "error: --point-to requires a path argument")
				return 1
			}
			i++
		case a == "--unpoint":
			unpoint = true
			i++
		case a == "-h" || a == "--help":
			printHelp(stdout)
			return 0
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(stderr, "error: unknown flag: %s\n", a)
			return 1
		default:
			// positional: "link" subcommand, link path, or skill name
			if a == "link" && !link && name == "" && linkPath == "" {
				link = true
				i++
				continue
			}
			if link && linkPath == "" {
				linkPath = a
				i++
				continue
			}
			if name != "" {
				fmt.Fprintf(stderr, "error: unexpected argument: %s\n", a)
				return 1
			}
			name = a
			i++
		}
	}

	// --note only with --add-dir
	if noteSet && !addDirSet {
		fmt.Fprintln(stderr, "error: --note is only valid with --add-dir")
		return 1
	}

	if bashIntegration && !fzf {
		fmt.Fprintln(stderr, "error: --bash-integration is only valid with --fzf")
		return 1
	}

	if colorFlag && noColorFlag {
		fmt.Fprintln(stderr, "error: --color and --no-color cannot be specified together")
		return 1
	}
	colorMode := ColorAuto
	if colorFlag {
		colorMode = ColorAlways
	}
	if noColorFlag {
		colorMode = ColorNever
	}
	style := newColorStyle(ResolveColor(colorMode, resolveStdoutTTY(opts, stdout), os.Getenv("NO_COLOR")))

	if dryRun && !link {
		fmt.Fprintln(stderr, "error: --dry-run is only valid with link")
		return 1
	}

	if link {
		if linkPath == "" {
			fmt.Fprintln(stderr, "error: link requires a path argument")
			return 1
		}
		if list || listDirs || addDirSet || removeSet {
			fmt.Fprintln(stderr, "error: link cannot be combined with --list, --list-dirs, --add-dir, or --remove-dir")
			return 1
		}
		if name != "" || header || pointSet || unpoint || fzf {
			fmt.Fprintln(stderr, "error: link cannot be combined with a skill name, --header, --point-to, --unpoint, or --fzf")
			return 1
		}
		if expandEnv {
			fmt.Fprintln(stderr, "error: --expand-env cannot be combined with link")
			return 1
		}
		disp := newPathDisplay(false, opts.DisplayEnv)
		return runLink(stdout, stderr, opts, linkPath, dryRun, style, disp)
	}

	// Root flags exclusive with each other and with skill name
	// (--expand-env is a global display option, not a root action flag)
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
		fmt.Fprintln(stderr, "error: root flags cannot be combined with a skill name")
		return 1
	}
	if rootCount > 0 && (header || pointSet || unpoint) {
		fmt.Fprintln(stderr, "error: skill options cannot be combined with root flags")
		return 1
	}

	// --fzf is list + picker; allowed with --list and --expand-env only.
	if fzf {
		if listDirs || addDirSet || removeSet {
			fmt.Fprintln(stderr, "error: --fzf cannot be combined with --list-dirs, --add-dir, or --remove-dir")
			return 1
		}
		if name != "" {
			fmt.Fprintln(stderr, "error: --fzf cannot be combined with a skill name")
			return 1
		}
		if header || pointSet || unpoint {
			fmt.Fprintln(stderr, "error: --fzf cannot be combined with --header, --point-to, or --unpoint")
			return 1
		}
	}

	if bashIntegration && expandEnv {
		fmt.Fprintln(stderr, "error: --expand-env cannot be combined with --bash-integration")
		return 1
	}

	// name-level exclusivity
	if pointSet && unpoint {
		fmt.Fprintln(stderr, "error: --point-to and --unpoint are mutually exclusive")
		return 1
	}
	if (pointSet || unpoint || header) && name == "" {
		fmt.Fprintln(stderr, "error: skill name is required")
		return 1
	}
	if (pointSet || unpoint) && header {
		fmt.Fprintln(stderr, "error: --header cannot be combined with --point-to or --unpoint")
		return 1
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
	case fzf && bashIntegration:
		return runBashIntegration(stdout, stderr, opts)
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
	case pointSet:
		return runPointTo(stdout, stderr, configDir, f, name, pointTo, disp)
	case unpoint:
		return runUnpoint(stdout, stderr, configDir, f, name)
	case name != "":
		return runShow(stdout, stderr, f, name, header, disp)
	default:
		// No root flags and no skill name: default action is list (same as --list).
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

	for i := range f.SkillDirs {
		if f.SkillDirs[i].Path == abs {
			if noteSet {
				f.SkillDirs[i].Note = note
				if err := saveConfig(configDir, f); err != nil {
					fmt.Fprintf(stderr, "error: %v\n", err)
					return 1
				}
			}
			fmt.Fprintf(stderr, "warning: skill dir already registered: %s\n", disp.format(abs))
			return 0
		}
	}

	f.SkillDirs = append(f.SkillDirs, SkillDirEntry{
		Path:    abs,
		Note:    note,
		AddedAt: time.Now().Format(time.RFC3339),
	})
	if err := saveConfig(configDir, f); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "added skill dir: %s\n", disp.format(abs))
	return 0
}

func runRemoveDir(stdout, stderr io.Writer, configDir string, f *File, dir string, disp pathDisplay) int {
	abs, err := resolvePath(dir)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	idx := -1
	for i, e := range f.SkillDirs {
		if e.Path == abs {
			idx = i
			break
		}
	}
	if idx < 0 {
		fmt.Fprintf(stderr, "error: skill dir not registered: %s\n", disp.format(abs))
		return 1
	}
	f.SkillDirs = append(f.SkillDirs[:idx], f.SkillDirs[idx+1:]...)
	if err := saveConfig(configDir, f); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "removed skill dir: %s\n", disp.format(abs))
	return 0
}
