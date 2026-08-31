## Expected

- Exit non-zero.
- Stderr mentions `--expand-env` and `link`.

## Side Effects

- None.

## Errors

- Mutual exclusion.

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
		t.Fatal("want non-zero for link with --expand-env")
	}
	if !strings.Contains(resp.Stderr, "error:") || !strings.Contains(resp.Stderr, "--expand-env") {
		t.Fatalf("stderr:\n%s", resp.Stderr)
	}
}
```
