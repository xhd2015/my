## Expected

- Exit non-zero.
- Stderr contains `error: pointed skill missing or invalid` (or equivalent with that meaning).

## Side Effects

- None.

## Errors

- Stale point.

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
		t.Fatal("want non-zero")
	}
	low := strings.ToLower(resp.Stderr)
	if !strings.Contains(resp.Stderr, "error:") {
		t.Fatalf("stderr:\n%s", resp.Stderr)
	}
	if !strings.Contains(low, "point") && !strings.Contains(low, "missing") && !strings.Contains(low, "invalid") {
		// prefer exact message when implemented
		if !strings.Contains(resp.Stderr, "pointed skill missing or invalid") {
			t.Fatalf("expected stale point error:\n%s", resp.Stderr)
		}
	}
}

```
