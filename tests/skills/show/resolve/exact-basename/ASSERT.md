## Expected

- Exit 0.
- Stdout starts with display path (`pathfmt.TildeHome`) to SKILL.md.
- Body includes Hello body.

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
	if !strings.HasPrefix(strings.TrimSpace(resp.Stdout), wantPath) && !strings.Contains(resp.Stdout, wantPath) {
		t.Fatalf("stdout missing skill path %q:\n%s", wantPath, resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, "Hello body") {
		t.Fatalf("stdout missing body:\n%s", resp.Stdout)
	}
}

```
