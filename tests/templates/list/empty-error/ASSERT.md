## Expected

- Exit 1.
- Stderr: `error: no template dirs registered` and `--add-dir` hint.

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
		t.Fatalf("want non-zero, stdout=%q", resp.Stdout)
	}
	if !strings.Contains(resp.Stderr, "error: no template dirs registered") {
		t.Fatalf("stderr=%q", resp.Stderr)
	}
	if !strings.Contains(resp.Stderr+resp.Stdout, "--add-dir") {
		t.Fatalf("missing hint:\n%s", resp.Stderr)
	}
}
```
