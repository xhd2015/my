package skills

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

func fileIsTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}

func ttyOr(override *bool, f *os.File) bool {
	if override != nil {
		return *override
	}
	return fileIsTerminal(f)
}

func lookPathOr(fn func(string) (string, error), name string) (string, error) {
	if fn != nil {
		return fn(name)
	}
	return exec.LookPath(name)
}

func runFZF(bin string, lines []string, fn func(bin string, lines []string) (selected string, code int, err error)) (selected string, code int, err error) {
	if fn != nil {
		return fn(bin, lines)
	}
	return defaultRunFZF(bin, lines)
}

func defaultRunFZF(bin string, lines []string) (string, int, error) {
	// Without --height, fzf uses the fullscreen alternate screen. Shell
	// integration (fzf --bash) prepends --height ${FZF_TMUX_HEIGHT:-40%}
	// so the picker stays in-place below the prompt.
	height := os.Getenv("FZF_TMUX_HEIGHT")
	if height == "" {
		height = "40%"
	}
	cmd := exec.Command(bin, "--height", height)
	input := strings.Join(lines, "\n")
	if len(lines) > 0 {
		input += "\n"
	}
	cmd.Stdin = strings.NewReader(input)
	var out bytes.Buffer
	cmd.Stdout = &out
	// fzf draws the TUI on stderr when stdout is captured.
	cmd.Stderr = os.Stderr
	err := cmd.Run()
	if err != nil {
		if ee, ok := err.(*exec.ExitError); ok {
			return "", ee.ExitCode(), nil
		}
		return "", 1, err
	}
	return strings.TrimRight(out.String(), "\r\n"), 0, nil
}

func runListFZF(stdout, stderr io.Writer, f *File, disp pathDisplay, opts Options) int {
	paths, empty := collectSkillFiles(f, stderr, disp)
	if empty {
		fmt.Fprintln(stderr, "error: no skill dirs registered")
		fmt.Fprintln(stderr, "hint: register a root with: my skills --add-dir <DIR>")
		return 1
	}

	if !ttyOr(opts.StdinIsTTY, os.Stdin) {
		fmt.Fprintln(stderr, "error: --fzf requires a terminal (stdin is not a tty)")
		return 1
	}
	if !ttyOr(opts.StdoutIsTTY, os.Stdout) {
		fmt.Fprintln(stderr, "error: --fzf requires a terminal (stdout is not a tty)")
		return 1
	}

	bin, err := lookPathOr(opts.LookPath, "fzf")
	if err != nil || bin == "" {
		fmt.Fprintln(stderr, "error: fzf not found")
		fmt.Fprintln(stderr, "hint: install fzf (https://github.com/junegunn/fzf)")
		return 1
	}

	displayToAbs := make(map[string]string, len(paths))
	lines := make([]string, 0, len(paths))
	for _, p := range paths {
		shown := disp.format(p)
		if _, ok := displayToAbs[shown]; !ok {
			displayToAbs[shown] = p
		}
		lines = append(lines, shown)
	}

	selected, code, err := runFZF(bin, lines, opts.RunFZF)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	if code != 0 {
		return code
	}
	selected = strings.TrimSpace(selected)
	if selected == "" {
		return 130
	}
	abs, ok := displayToAbs[selected]
	if !ok {
		fmt.Fprintf(stderr, "error: fzf selection not in list: %s\n", selected)
		return 1
	}
	fmt.Fprintln(stdout, abs)
	return 0
}
