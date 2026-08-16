## Expected

- Exit 1.
- Stderr contains `error: fzf not found` and an install hint.
- RunFZF not invoked.

## Errors

- Fatal: fzf missing.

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
	if !strings.Contains(resp.Stderr, "error: fzf not found") {
		t.Fatalf("stderr missing fzf not found:\n%s", resp.Stderr)
	}
	if !strings.Contains(resp.Stderr, "hint:") {
		t.Fatalf("stderr missing hint:\n%s", resp.Stderr)
	}
	if len(resp.FzfLines) != 0 {
		t.Fatalf("RunFZF must not run; lines=%v", resp.FzfLines)
	}
}
```
