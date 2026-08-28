package files

import (
	"errors"
	"fmt"
	"io"
	"os"

	lessflags "github.com/xhd2015/less-flags"
	libfiles "github.com/xhd2015/my/lib/files"
)

// Options configures an in-process files.Run invocation.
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

// Run executes `my files` with args (tokens after the "files" subcommand).
func Run(args []string, opts Options) int {
	stdout := opts.Stdout
	if stdout == nil {
		stdout = os.Stdout
	}
	stderr := opts.Stderr
	if stderr == nil {
		stderr = os.Stderr
	}

	var (
		list       bool
		fzf        bool
		addPath    string
		removePath string
		moveArgs   []string
		note       *string
		expandEnv  bool
	)

	remain, err := lessflags.Bool("--list", &list).
		Bool("--fzf", &fzf).
		String("--add", &addPath).
		String("--remove,--rm", &removePath).
		Varargs("--move,--mv", &moveArgs, lessflags.WithNArgs(2)).
		String("--note", &note).
		Bool("--expand-env", &expandEnv).
		Help("-h,--help", helpText).
		HelpNoExit().
		Parse(args)
	if errors.Is(err, lessflags.ErrHelp) {
		return 0
	}
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if len(remain) != 0 {
		fmt.Fprintf(stderr, "error: unexpected argument: %s\n", remain[0])
		return 1
	}

	noteVal := ""
	noteSet := note != nil
	if noteSet {
		noteVal = *note
	}

	addSet := addPath != ""
	removeSet := removePath != ""
	moveSet := moveArgs != nil

	rootCount := 0
	if list {
		rootCount++
	}
	if fzf {
		rootCount++
	}
	if addSet {
		rootCount++
	}
	if removeSet {
		rootCount++
	}
	if moveSet {
		rootCount++
	}
	if rootCount > 1 {
		fmt.Fprintln(stderr, "error: --list, --fzf, --add, --remove/--rm, and --move/--mv are mutually exclusive")
		return 1
	}
	if noteSet && !addSet {
		fmt.Fprintln(stderr, "error: --note is only valid with --add")
		return 1
	}

	configDir, err := resolveConfigDir(opts)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	st := &libfiles.Store{ConfigDir: configDir}
	disp := newPathDisplay(expandEnv, opts.DisplayEnv)

	switch {
	case fzf:
		return runListFZF(stdout, stderr, st, disp, opts)
	case addSet:
		return runAdd(stdout, stderr, st, addPath, noteVal, noteSet, disp)
	case removeSet:
		return runRemove(stdout, stderr, st, removePath, disp)
	case moveSet:
		return runMove(stdout, stderr, st, moveArgs[0], moveArgs[1], disp)
	default:
		return runList(stdout, stderr, st, disp)
	}
}

func runAdd(stdout, stderr io.Writer, st *libfiles.Store, path, note string, noteSet bool, disp pathDisplay) int {
	ent, dup, err := st.Add(path, note, noteSet)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if dup {
		fmt.Fprintf(stderr, "warning: path already registered: %s\n", disp.format(ent.Path))
		return 0
	}
	fmt.Fprintf(stdout, "added: %s\n", disp.format(ent.Path))
	return 0
}

func runRemove(stdout, stderr io.Writer, st *libfiles.Store, path string, disp pathDisplay) int {
	ent, err := st.Remove(path)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "removed: %s\n", disp.format(ent.Path))
	return 0
}

func runMove(stdout, stderr io.Writer, st *libfiles.Store, oldPath, newPath string, disp pathDisplay) int {
	oldAbs, err := resolvePath(oldPath)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	ent, err := st.Move(oldPath, newPath)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "moved: %s → %s\n", disp.format(oldAbs), disp.format(ent.Path))
	return 0
}

func runList(stdout, stderr io.Writer, st *libfiles.Store, disp pathDisplay) int {
	entries, err := st.List()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if len(entries) == 0 {
		fmt.Fprintln(stderr, "error: no paths registered")
		fmt.Fprintln(stderr, "hint: register with: my files --add <PATH>")
		return 1
	}
	for _, e := range libfiles.Rank(entries) {
		fmt.Fprintln(stdout, formatListLine(e, disp))
	}
	fmt.Fprintf(stdout, "%d paths\n", len(entries))
	return 0
}
