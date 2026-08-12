## Expected

- Exit 0.
- Stderr contains `warning: skill dir missing:` and the missing display path (`pathfmt.TildeHome`).
- Stdout still lists skill-ok.

## Side Effects

- None.

## Errors

- Non-fatal missing root.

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
	if !strings.Contains(resp.Stderr, "warning: skill dir missing:") {
		t.Fatalf("missing root warning absent:\n%s", resp.Stderr)
	}
	if !strings.Contains(resp.Stderr, displayPath(req.SkillRootA)) {
		t.Fatalf("warning missing display path %q:\n%s", displayPath(req.SkillRootA), resp.Stderr)
	}
	if !strings.Contains(resp.Stdout, "skill-ok") {
		t.Fatalf("stdout should still list skill-ok:\n%s", resp.Stdout)
	}
}

```
