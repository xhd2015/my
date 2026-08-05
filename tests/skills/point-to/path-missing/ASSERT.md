## Expected

- Exit 1.
- Stderr `error:`.

## Side Effects

- No point written.

## Errors

- Path missing.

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
	if !strings.Contains(resp.Stderr, "error:") {
		t.Fatalf("stderr:\n%s", resp.Stderr)
	}
}

```
