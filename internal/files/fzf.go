package files

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"

	libfiles "github.com/xhd2015/my/lib/files"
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

func runListFZF(stdout, stderr io.Writer, st *libfiles.Store, disp pathDisplay, opts Options) int {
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

	if !ttyOr(opts.StdinIsTTY, os.Stdin) {
		fmt.Fprintln(stderr, "error: --fzf requires a terminal (stdin is not a tty)")
		return 1
	}

	bin, err := lookPathOr(opts.LookPath, "fzf")
	if err != nil || bin == "" {
		fmt.Fprintln(stderr, "error: fzf not found")
		fmt.Fprintln(stderr, "hint: install fzf (https://github.com/junegunn/fzf)")
		return 1
	}

	displayToAbs := make(map[string]string, len(entries))
	lines := make([]string, 0, len(entries))
	for _, e := range libfiles.Rank(entries) {
		shown := formatListLine(e, disp)
		if _, ok := displayToAbs[shown]; !ok {
			displayToAbs[shown] = e.Path
		}
		lines = append(lines, shown)
	}

	selected, code, err := runFZF(bin, lines, opts.RunFZF)
	if err != nil {
		fmt.Fprintf(stderr, "error: fzf: %v\n", err)
		return 1
	}
	if code == 130 || selected == "" {
		return 130
	}
	if code != 0 {
		return code
	}
	abs, ok := displayToAbs[selected]
	if !ok {
		abs = selected
	}
	fmt.Fprintln(stdout, abs)
	return 0
}
