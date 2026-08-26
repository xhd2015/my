## Expected

- Exit 1.
- Stderr mentions mutually exclusive / cannot be combined.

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
		t.Fatalf("stderr=%q", resp.Stderr)
	}
	low := strings.ToLower(resp.Stderr)
	if !strings.Contains(low, "cannot be combined") && !strings.Contains(low, "mutually exclusive") {
		t.Fatalf("stderr=%q", resp.Stderr)
	}
}
```
