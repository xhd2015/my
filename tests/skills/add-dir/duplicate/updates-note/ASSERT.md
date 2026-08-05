## Expected

- Exit 0.
- Warning on stderr.
- Note is `updated`.

## Side Effects

- Single entry retained.

## Errors

- Warning.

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
		t.Fatalf("exit = %d", resp.ExitCode)
	}
	if !strings.Contains(resp.Stderr, "warning: skill dir already registered:") {
		t.Fatalf("stderr:\n%s", resp.Stderr)
	}
	f, err := parseSkillsJSON(resp.SkillsJSON)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.SkillDirs) != 1 || f.SkillDirs[0].Note != "updated" {
		t.Fatalf("note not updated: %+v", f.SkillDirs)
	}
}

```
