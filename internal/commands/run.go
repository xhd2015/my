package commands

import (
	"errors"
	"fmt"
	"io"
	"os"

	lessflags "github.com/xhd2015/less-flags"
	libcommands "github.com/xhd2015/my/lib/commands"
)

// Options configures an in-process commands.Run invocation.
type Options struct {
	ConfigDir string
	Stdout    io.Writer
	Stderr    io.Writer

	StdinIsTTY  *bool
	StdoutIsTTY *bool
	LookPath    func(name string) (string, error)
	RunFZF      func(bin string, lines []string) (selected string, code int, err error)
}

// Run executes `my commands` with args (tokens after the "commands" subcommand).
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
		addCmd     string
		removeCmd  string
		note       *string
	)

	remain, err := lessflags.Bool("--list", &list).
		Bool("--fzf", &fzf).
		String("--add", &addCmd).
		String("--remove,--rm", &removeCmd).
		String("--note", &note).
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

	addSet := addCmd != ""
	removeSet := removeCmd != ""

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
	if rootCount > 1 {
		fmt.Fprintln(stderr, "error: --list, --fzf, --add, and --remove/--rm are mutually exclusive")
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
	st := &libcommands.Store{ConfigDir: configDir}

	switch {
	case fzf:
		return runListFZF(stdout, stderr, st, opts)
	case addSet:
		return runAdd(stdout, stderr, st, addCmd, noteVal, noteSet)
	case removeSet:
		return runRemove(stdout, stderr, st, removeCmd)
	default:
		return runList(stdout, stderr, st)
	}
}

func resolveConfigDir(opts Options) (string, error) {
	if opts.ConfigDir != "" {
		return opts.ConfigDir, nil
	}
	return libcommands.DefaultConfigDir()
}

func runAdd(stdout, stderr io.Writer, st *libcommands.Store, command, note string, noteSet bool) int {
	ent, dup, err := st.Add(command, note, noteSet)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if dup {
		fmt.Fprintf(stderr, "warning: already registered: %s\n", ent.Command)
		return 0
	}
	fmt.Fprintf(stdout, "added: %s\n", ent.Command)
	return 0
}

func runRemove(stdout, stderr io.Writer, st *libcommands.Store, command string) int {
	ent, err := st.Remove(command)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "removed: %s\n", ent.Command)
	return 0
}

func runList(stdout, stderr io.Writer, st *libcommands.Store) int {
	entries, err := st.List()
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if len(entries) == 0 {
		fmt.Fprintln(stderr, "error: no commands registered")
		fmt.Fprintln(stderr, "hint: register with: my commands --add <COMMAND>")
		return 1
	}
	for _, e := range libcommands.Rank(entries) {
		title := libcommands.Title(e)
		if title != e.Command {
			fmt.Fprintf(stdout, "  %s\n", title)
			fmt.Fprintf(stdout, "    %s\n", e.Command)
		} else {
			fmt.Fprintf(stdout, "  %s\n", e.Command)
		}
	}
	fmt.Fprintf(stdout, "\n%d commands\n", len(entries))
	return 0
}
