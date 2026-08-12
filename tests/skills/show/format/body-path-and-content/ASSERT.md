## Expected

- Exit 0.
- First line is display path (`pathfmt.TildeHome`) to SKILL.md.
- Then blank line then file contents.
- Stdout ends with trailing newline.
- Body includes Line one and Line two.

## Side Effects

- None.

## Errors

- None.

## Exit Code

- `0`

```go
import (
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
	wantPath := displayPath(filepath.Join(req.SkillDir, "SKILL.md"))
	lines := strings.Split(resp.Stdout, "\n")
	if len(lines) < 3 {
		t.Fatalf("too few lines:\n%q", resp.Stdout)
	}
	if lines[0] != wantPath {
		t.Fatalf("first line = %q want %q", lines[0], wantPath)
	}
	if lines[1] != "" {
		t.Fatalf("second line should be blank, got %q", lines[1])
	}
	if !strings.Contains(resp.Stdout, "Line one") || !strings.Contains(resp.Stdout, "Line two") {
		t.Fatalf("body missing:\n%s", resp.Stdout)
	}
	if !strings.HasSuffix(resp.Stdout, "\n") {
		t.Fatal("stdout must end with trailing newline")
	}
}

```
