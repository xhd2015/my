## Expected

- Exit 1.
- Stderr `error: skill directory missing SKILL.md`.

## Side Effects

- None.

## Errors

- Missing SKILL.md.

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
	if resp.ExitCode != 1 {
		t.Fatalf("exit=%d want 1 stderr=%q", resp.ExitCode, resp.Stderr)
	}
	if !strings.Contains(resp.Stderr, "error: skill directory missing SKILL.md") {
		t.Fatalf("stderr:\n%s", resp.Stderr)
	}
}
```
