## Expected

- Exit 0.
- Body is from pointed path (WINNER).
- Stdout path is pointed skill SKILL.md display path (`pathfmt.TildeHome`).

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
	if !strings.Contains(resp.Stdout, "WINNER") {
		t.Fatalf("should show pointed body:\n%s", resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, displayPath(req.SkillDir)) {
		t.Fatalf("should show pointed display path %q:\n%s", displayPath(req.SkillDir), resp.Stdout)
	}
}

```
