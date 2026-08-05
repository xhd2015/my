## Expected

- Exit 0.
- skills.json note equals provided note.
- Stdout added message.

## Side Effects

- None.

## Errors

- None.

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
	if !strings.Contains(resp.Stdout, "added skill dir:") {
		t.Fatalf("stdout:\n%s", resp.Stdout)
	}
	f, err := parseSkillsJSON(resp.SkillsJSON)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.SkillDirs) != 1 || f.SkillDirs[0].Note != req.Note {
		t.Fatalf("note mismatch: %+v want %q", f.SkillDirs, req.Note)
	}
}

```
