## Expected

- Exit 0 (points alone suffice — not the empty error).
- Stdout lists external name with SOURCE point and path.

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
		t.Fatalf("exit = %d want 0 stderr=%q stdout=%q", resp.ExitCode, resp.Stderr, resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, req.SkillName) {
		t.Fatalf("missing point name:\n%s", resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, displayPath(req.SkillDir)) {
		t.Fatalf("missing skill display path %q:\n%s", displayPath(req.SkillDir), resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, "point") {
		t.Fatalf("missing SOURCE point:\n%s", resp.Stdout)
	}
}

```
