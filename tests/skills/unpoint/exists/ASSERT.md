## Expected

- Exit 0.
- Stdout contains `unpointed` and name.
- points map no longer has name.

## Side Effects

- Filesystem skill dir unchanged.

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
		t.Fatalf("exit=%d stderr=%q", resp.ExitCode, resp.Stderr)
	}
	if !strings.Contains(resp.Stdout, "unpointed") || !strings.Contains(resp.Stdout, req.SkillName) {
		t.Fatalf("stdout:\n%s", resp.Stdout)
	}
	f, err := parseSkillsJSON(resp.SkillsJSON)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f.Points[req.SkillName]; ok {
		t.Fatalf("point still present: %+v", f.Points)
	}
}

```
