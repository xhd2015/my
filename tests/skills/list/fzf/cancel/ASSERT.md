## Expected

- Exit 130.
- Stdout empty (no path, no `error:`).

## Errors

- User cancel (silent).

## Exit Code

- `130`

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
	if resp.ExitCode != 130 {
		t.Fatalf("exit=%d want 130 stderr=%q", resp.ExitCode, resp.Stderr)
	}
	if resp.Stdout != "" {
		t.Fatalf("cancel must not print a path: %q", resp.Stdout)
	}
	if strings.Contains(resp.Stderr, "error:") {
		t.Fatalf("cancel must not print error::\n%s", resp.Stderr)
	}
}
```
