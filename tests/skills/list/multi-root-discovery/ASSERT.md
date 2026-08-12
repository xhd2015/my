## Expected

- Exit 0.
- Stdout lists skill-a and skill-b.
- SOURCE column shows `dir` for discovered skills.
- Paths are skill directory paths.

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
		t.Fatalf("exit = %d stderr=%q", resp.ExitCode, resp.Stderr)
	}
	for _, name := range []string{"skill-a", "skill-b"} {
		if !strings.Contains(resp.Stdout, name) {
			t.Fatalf("stdout missing %q:\n%s", name, resp.Stdout)
		}
	}
	if !strings.Contains(resp.Stdout, "dir") {
		t.Fatalf("stdout missing SOURCE dir:\n%s", resp.Stdout)
	}
	skillA := filepath.Join(req.SkillRootA, "skill-a")
	if !strings.Contains(resp.Stdout, displayPath(skillA)) &&
		!strings.Contains(resp.Stdout, displayPath(req.SkillRootA)) {
		// PATH column uses display path (pathfmt.TildeHome)
		t.Fatalf("stdout missing skill display path under root A:\n%s", resp.Stdout)
	}
}

```
