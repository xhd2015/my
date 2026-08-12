## Expected

- Exit 0.
- Stderr contains `warning: skill dir already registered:` and path.
- Still one skill_dirs entry.

## Side Effects

- No duplicate rows.

## Errors

- Warning only.

## Exit Code

- `0`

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
	if resp.ExitCode != 0 {
		t.Fatalf("exit = %d stderr=%q", resp.ExitCode, resp.Stderr)
	}
	if !strings.Contains(resp.Stderr, "warning: skill dir already registered:") {
		t.Fatalf("stderr missing warning:\n%s", resp.Stderr)
	}
	if !strings.Contains(resp.Stderr, displayPath(req.SkillRootA)) {
		t.Fatalf("warning missing display path %q:\n%s", displayPath(req.SkillRootA), resp.Stderr)
	}
	f, err := parseSkillsJSON(resp.SkillsJSON)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.SkillDirs) != 1 {
		t.Fatalf("count = %d want 1", len(f.SkillDirs))
	}
}

```
