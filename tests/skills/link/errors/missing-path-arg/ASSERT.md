## Expected

- Exit 1.
- Stderr `error: link requires a path argument`.

## Side Effects

- None.

## Errors

- Missing arg.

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
		t.Fatalf("exit=%d want 1", resp.ExitCode)
	}
	if !strings.Contains(resp.Stderr, "error: link requires a path argument") {
		t.Fatalf("stderr:\n%s", resp.Stderr)
	}
}
```
