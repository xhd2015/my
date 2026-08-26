## Expected

- Exit 1.
- Stderr `error: template dir not registered:`.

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
	if !strings.Contains(resp.Stderr, "error: template dir not registered:") {
		t.Fatalf("stderr=%q", resp.Stderr)
	}
}
```
