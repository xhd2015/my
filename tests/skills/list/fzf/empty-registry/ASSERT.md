## Expected

- Exit 1.
- Stderr: `error: no skill dirs registered` and `--add-dir` hint.
- RunFZF not invoked.

## Errors

- Empty registry.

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
	if !strings.Contains(resp.Stderr, "error: no skill dirs registered") {
		t.Fatalf("stderr:\n%s", resp.Stderr)
	}
	if !strings.Contains(resp.Stderr, "--add-dir") {
		t.Fatalf("missing add-dir hint:\n%s", resp.Stderr)
	}
	if len(resp.FzfLines) != 0 {
		t.Fatalf("RunFZF must not run; lines=%v", resp.FzfLines)
	}
}
```
