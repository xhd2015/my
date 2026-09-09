package skills

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	bashFzfStart = "# >>> my skills fzf >>>"
	bashFzfEnd   = "# <<< my skills fzf <<<"
)

// Canonical marked block written by --fzf --bash-integration.
// Do not bind "\C-;": ';' is 0x3B and 0x3B&0x1F==0x1B, so readline
// registers ESC, not Ctrl+;. Ask the terminal for modifyOtherKeys /
// CSI u and bind those sequences instead.
const bashFzfSnippet = `# >>> my skills fzf >>>
__my_skills_fzf_widget() {
  local selected code
  selected="$(my skills --fzf)"
  code=$?
  if [[ $code -ne 0 || -z $selected ]]; then
    return "$code"
  fi
  READLINE_LINE="${READLINE_LINE:0:$READLINE_POINT}${selected}${READLINE_LINE:$READLINE_POINT}"
  READLINE_POINT=$(( READLINE_POINT + ${#selected} ))
}
# Ctrl+; is not a C0 control. Enable modifyOtherKeys so the terminal
# sends a distinct sequence; bind xterm + CSI-u forms.
# bind requires readline (interactive shells only); bash -lc would warn.
if [[ $- == *i* ]]; then
  if [[ -t 2 && ${TERM:-dumb} != dumb ]]; then
    printf '\033[>4;1m' >&2
  fi
  bind -m emacs-standard -x '"\e[27;5;59~": __my_skills_fzf_widget'
  bind -m emacs-standard -x '"\e[59;5u": __my_skills_fzf_widget'
  bind -m vi-insert -x '"\e[27;5;59~": __my_skills_fzf_widget'
  bind -m vi-insert -x '"\e[59;5u": __my_skills_fzf_widget'
fi
# <<< my skills fzf <<<
`

func runBashIntegration(stdout, stderr io.Writer, opts Options) int {
	bin, err := lookPathOr(opts.LookPath, "fzf")
	if err != nil || bin == "" {
		fmt.Fprintln(stderr, "error: fzf not found")
		fmt.Fprintln(stderr, "hint: install fzf (https://github.com/junegunn/fzf)")
		return 1
	}

	home, err := resolveHomeDir(opts)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}

	rcPath, ok := resolveBashRC(home)
	if !ok {
		fmt.Fprintln(stderr, "error: no bash rc file found (expected ~/.bash_profile or ~/.bashrc)")
		return 1
	}
	if abs, absErr := filepath.Abs(rcPath); absErr == nil {
		rcPath = abs
	}

	return upsertBashFzfBlock(stdout, stderr, rcPath)
}

func resolveHomeDir(opts Options) (string, error) {
	if opts.HomeDir != "" {
		return opts.HomeDir, nil
	}
	return os.UserHomeDir()
}

func resolveBashRC(home string) (string, bool) {
	profile := filepath.Join(home, ".bash_profile")
	if fileExists(profile) {
		return profile, true
	}
	bashrc := filepath.Join(home, ".bashrc")
	if fileExists(bashrc) {
		return bashrc, true
	}
	return "", false
}

func fileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return !info.IsDir()
}

func upsertBashFzfBlock(stdout, stderr io.Writer, rcPath string) int {
	data, err := os.ReadFile(rcPath)
	if err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	content := string(data)
	startIdx := strings.Index(content, bashFzfStart)
	endIdx := strings.Index(content, bashFzfEnd)

	switch {
	case startIdx < 0 && endIdx < 0:
		out := content
		if len(out) > 0 && !strings.HasSuffix(out, "\n") {
			out += "\n"
		}
		out += bashFzfSnippet
		if err := os.WriteFile(rcPath, []byte(out), 0o644); err != nil {
			fmt.Fprintf(stderr, "error: %v\n", err)
			return 1
		}
		fmt.Fprintf(stdout, "installed bash integration in %s\n", rcPath)
		fmt.Fprintf(stdout, "hint: source %s  # or open a new shell\n", rcPath)
		return 0
	case startIdx < 0 || endIdx < 0 || endIdx < startIdx:
		fmt.Fprintf(stderr, "error: broken my skills fzf markers in %s\n", rcPath)
		return 1
	}

	regionEnd := endIdx + len(bashFzfEnd)
	if regionEnd < len(content) && content[regionEnd] == '\n' {
		regionEnd++
	}
	if content[startIdx:regionEnd] == bashFzfSnippet {
		fmt.Fprintf(stdout, "bash integration already installed: %s\n", rcPath)
		return 0
	}

	out := content[:startIdx] + bashFzfSnippet + content[regionEnd:]
	if err := os.WriteFile(rcPath, []byte(out), 0o644); err != nil {
		fmt.Fprintf(stderr, "error: %v\n", err)
		return 1
	}
	fmt.Fprintf(stdout, "updated bash integration in %s\n", rcPath)
	fmt.Fprintf(stdout, "hint: source %s  # or open a new shell\n", rcPath)
	return 0
}
