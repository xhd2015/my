## Expected

- Exit 0.
- Stdout contains `linked` and no `\x1b`.

## Side Effects

- Symlink created.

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
		t.Fatalf("exit=%d stderr=%q", resp.ExitCode, resp.Stderr)
	}
	if !strings.Contains(resp.Stdout, "linked") {
		t.Fatalf("stdout:\n%s", resp.Stdout)
	}
	if strings.Contains(resp.Stdout, "\x1b") {
		t.Fatalf("want no ANSI:\n%q", resp.Stdout)
	}
}
```
