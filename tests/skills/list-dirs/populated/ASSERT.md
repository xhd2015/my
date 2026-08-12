## Expected

- Exit 0.
- Stdout contains the skill root display path (`pathfmt.TildeHome`).
- Stdout contains the note.

## Side Effects

- Config unchanged.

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
		t.Fatalf("exit = %d\nstderr=%q", resp.ExitCode, resp.Stderr)
	}
	if !strings.Contains(resp.Stdout, displayPath(req.SkillRootA)) {
		t.Fatalf("stdout missing display path %q:\n%s", displayPath(req.SkillRootA), resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, req.Note) {
		t.Fatalf("stdout missing note %q:\n%s", req.Note, resp.Stdout)
	}
}

```
