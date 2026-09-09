# Scenario

**Feature**: `--fzf --bash-integration` upserts a bash fzf widget (no picker)

```
# isolated HomeDir; LookPath injected; TTY not required; RunFZF must not run
Caller -> Skills library --fzf --bash-integration -> HomeDir bash rc Marked block + stdout verb
```

## Preconditions

- Args default `["--fzf", "--bash-integration"]`.
- `FzfHarness` injects LookPath (fzf present) + RunFZF (must stay unused).
- `HomeDir` is a fresh `t.TempDir()` — never the real home.
- Stdin/stdout TTY injected `no` (installer must not require a TTY).
- Leaves create `.bash_profile` / `.bashrc` only when the scenario needs them.

## Steps

1. Allocate fake HomeDir.
2. Set installer args and fzf LookPath harness.
3. Descendants seed rc files and override flags / LookPath.

```go
import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xhd2015/doctest/session"
)

const (
	bashFzfStart = "# >>> my skills fzf >>>"
	bashFzfEnd   = "# <<< my skills fzf <<<"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.HomeDir = mustAbs(t.TempDir())
	req.Args = []string{"--fzf", "--bash-integration"}
	req.FzfHarness = true
	req.StdinTTY = "no"
	req.StdoutTTY = "no"
	return nil
}

func homeFile(req *Request, name string) string {
	return filepath.Join(req.HomeDir, name)
}

func writeHomeFile(req *Request, name, content string) (string, error) {
	p := homeFile(req, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		return "", err
	}
	return p, nil
}

func snapshotPreRc(req *Request) error {
	if req.RcPath == "" {
		return nil
	}
	data, err := os.ReadFile(req.RcPath)
	if err != nil {
		return err
	}
	req.PreRcBytes = data
	return nil
}

func assertNoFzfRun(t *testing.T, resp *Response) {
	t.Helper()
	if len(resp.FzfLines) != 0 {
		t.Fatalf("RunFZF must not run; lines=%v", resp.FzfLines)
	}
}

func assertSnippet(t *testing.T, body string) {
	t.Helper()
	for _, needle := range []string{
		bashFzfStart,
		bashFzfEnd,
		"$-",
		"*i*",
		"bind",
		`\e[27;5;59~`,
		`\e[59;5u`,
		"[>4;1m",
		"my skills --fzf",
		"READLINE_POINT",
	} {
		if !strings.Contains(body, needle) {
			t.Fatalf("rc missing %q:\n%s", needle, body)
		}
	}
}

func assertRcUnchanged(t *testing.T, req *Request, resp *Response) {
	t.Helper()
	if !bytes.Equal(resp.RcBytes, req.PreRcBytes) {
		t.Fatalf("rc mutated:\n got %q\nwant %q", resp.RcBytes, req.PreRcBytes)
	}
}

func countMarkers(body string) (start, end int) {
	return strings.Count(body, bashFzfStart), strings.Count(body, bashFzfEnd)
}
```
