## Expected

- Exit 0.
- Stdout (trimmed) is `(no skill dirs registered)`.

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
	_ = req
	if err != nil {
		t.Fatal(err)
	}
	if resp.ExitCode != 0 {
		t.Fatalf("exit = %d, want 0\nstderr=%q", resp.ExitCode, resp.Stderr)
	}
	if strings.TrimSpace(resp.Stdout) != "(no skill dirs registered)" {
		t.Fatalf("stdout = %q, want %q", strings.TrimSpace(resp.Stdout), "(no skill dirs registered)")
	}
}

```
