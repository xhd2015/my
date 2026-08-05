## Expected

- Exit 1.
- Stderr starts with or contains `error:`.

## Side Effects

- skills.json not created or skill_dirs still empty.

## Errors

- Path missing.

## Exit Code

- `1`

```go
import (
	"strings"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Assert(t *testing.T, d *session.Doctest, req *Request, resp *Response, err error) {
	_ = d
	_ = req
	if err != nil {
		t.Fatal(err)
	}
	if resp.ExitCode == 0 {
		t.Fatal("want non-zero exit")
	}
	if !strings.Contains(resp.Stderr, "error:") {
		t.Fatalf("stderr missing error:\n%s", resp.Stderr)
	}
	f, _ := parseSkillsJSON(resp.SkillsJSON)
	if f != nil && len(f.SkillDirs) != 0 {
		t.Fatalf("should not register missing dir: %+v", f.SkillDirs)
	}
}

```
