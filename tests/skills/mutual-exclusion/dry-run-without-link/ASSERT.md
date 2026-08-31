## Expected

- Exit non-zero.
- Stderr `error: --dry-run is only valid with link`.

## Side Effects

- None.

## Errors

- Flag scope.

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
		t.Fatal("want non-zero for --dry-run without link")
	}
	if !strings.Contains(resp.Stderr, "error: --dry-run is only valid with link") {
		t.Fatalf("stderr:\n%s", resp.Stderr)
	}
}
```
