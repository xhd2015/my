## Expected

- Exit 0.
- Shows folder-x SKILL.md; body has Fancy content.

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
		t.Fatalf("display path missing %q:\n%s", displayPath(req.SkillDir), resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, "Fancy content") {
		t.Fatalf("body missing:\n%s", resp.Stdout)
	}
}

```
