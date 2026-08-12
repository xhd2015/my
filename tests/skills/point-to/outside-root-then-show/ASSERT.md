## Expected

- First invocation exit 0 (point-to succeeds with empty skill_dirs).
- Second invocation (show) exit 0.
- Show stdout includes skill display path (`pathfmt.TildeHome`) and `EXTERNAL_BODY`.
- `points[external-alias]` remains set; `skill_dirs` still empty.

## Side Effects

- Config-only for point-to; show is read-only.

## Errors

- None.

## Exit Code

- `0` (both invocations)

```go
import (
	"strings"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Assert(t *testing.T, d *session.Doctest, req *Request, resp *Response, err error) {
	_ = d
	if err != nil {
		t.Fatal(err)
	}
	if resp.FirstExitCode != 0 {
		t.Fatalf("point-to exit=%d stderr=%q", resp.FirstExitCode, resp.FirstStderr)
	}
	if resp.ExitCode != 0 {
		t.Fatalf("show exit=%d stderr=%q", resp.ExitCode, resp.Stderr)
	}
	if !strings.Contains(resp.Stdout, displayPath(req.SkillDir)) {
		t.Fatalf("show missing skill display path %q:\n%s", displayPath(req.SkillDir), resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, "EXTERNAL_BODY") {
		t.Fatalf("show missing body:\n%s", resp.Stdout)
	}
	f, err := parseSkillsJSON(resp.SkillsJSON)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.SkillDirs) != 0 {
		t.Fatalf("skill_dirs should stay empty: %+v", f.SkillDirs)
	}
	p, ok := f.Points[req.SkillName]
	if !ok || p.Path != req.ToDir {
		t.Fatalf("points = %+v", f.Points)
	}
}
```
