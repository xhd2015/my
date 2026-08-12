## Expected

- Exit 0.
- First line equals `pathfmt.TildeHome(join(SkillDir, "SKILL.md"))`.
- First line starts with `~` and does not start with absolute home.
- Body includes `HOME_SHOW_BODY`.

## Side Effects

- None.

## Errors

- None.

## Exit Code

- `0`

```go
import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Assert(t *testing.T, d *session.Doctest, req *Request, resp *Response, err error) {
	_ = d
	if err != nil {
		t.Fatal(err)
	}
	if resp.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%q", resp.ExitCode, resp.Stderr)
	}
	absMD := filepath.Join(req.SkillDir, "SKILL.md")
	wantPath := displayPath(absMD)
	if !strings.HasPrefix(wantPath, "~") {
		t.Fatalf("fixture not under home: displayPath(%q)=%q", absMD, wantPath)
	}
	lines := strings.Split(resp.Stdout, "\n")
	if len(lines) < 1 {
		t.Fatalf("empty stdout")
	}
	if lines[0] != wantPath {
		t.Fatalf("first line = %q want %q", lines[0], wantPath)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(lines[0], home) {
		t.Fatalf("first line must not start with absolute home %q: %q", home, lines[0])
	}
	if !strings.Contains(resp.Stdout, "HOME_SHOW_BODY") {
		t.Fatalf("body missing:\n%s", resp.Stdout)
	}
}
```
