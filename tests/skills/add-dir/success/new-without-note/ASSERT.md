## Expected

- Exit 0.
- Stdout contains `added skill dir:` and display path (`pathfmt.TildeHome`).
- skills.json path remains absolute.
- skills.json has one skill_dirs entry with that path.
- added_at non-empty RFC3339-like.

## Side Effects

- Creates skills.json if missing.

## Errors

- None.

## Exit Code

- `0`

```go
import (
	"path/filepath"
	"strings"
	"testing"
	"time"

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
	if !strings.Contains(resp.Stdout, "added skill dir:") {
		t.Fatalf("stdout missing added message:\n%s", resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, displayPath(req.SkillRootA)) {
		t.Fatalf("stdout missing display path %q:\n%s", displayPath(req.SkillRootA), resp.Stdout)
	}
	f, err := parseSkillsJSON(resp.SkillsJSON)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.SkillDirs) != 1 {
		t.Fatalf("skill_dirs count = %d, want 1", len(f.SkillDirs))
	}
	e := f.SkillDirs[0]
	if e.Path != req.SkillRootA {
		t.Fatalf("path = %q want %q", e.Path, req.SkillRootA)
	}
	if !filepath.IsAbs(e.Path) {
		t.Fatalf("path not absolute: %q", e.Path)
	}
	if strings.TrimSpace(e.AddedAt) == "" {
		t.Fatal("added_at empty")
	}
	if _, err := time.Parse(time.RFC3339, e.AddedAt); err != nil {
		// allow RFC3339Nano etc.
		if _, err2 := time.Parse(time.RFC3339Nano, e.AddedAt); err2 != nil {
			t.Fatalf("added_at not parseable: %q", e.AddedAt)
		}
	}
}

```
