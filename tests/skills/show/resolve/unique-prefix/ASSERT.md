## Expected

- Exit 0.
- Resolves to consolidate-skill-doc; body contains Consolidate me.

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
		t.Fatalf("exit=%d stderr=%q", resp.ExitCode, resp.Stderr)
	}
	if !strings.Contains(resp.Stdout, displayPath(req.SkillDir)) {
		t.Fatalf("expected display path under %q:\n%s", displayPath(req.SkillDir), resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, "Consolidate me") {
		t.Fatalf("body missing:\n%s", resp.Stdout)
	}
}

```
