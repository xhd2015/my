## Expected

- Exit 1.
- Stderr `--color and --no-color cannot be specified together`.

## Side Effects

- None.

## Errors

- Flag conflict.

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
	if !strings.Contains(resp.Stderr, "--color and --no-color cannot be specified together") {
		t.Fatalf("stderr:\n%s", resp.Stderr)
	}
}
```
