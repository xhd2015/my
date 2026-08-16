## Expected

- Exit non-zero.
- Stderr mentions `--fzf` and `--list-dirs`.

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
		t.Fatal("want non-zero for --fzf with --list-dirs")
	}
	if !strings.Contains(resp.Stderr, "error:") {
		t.Fatalf("stderr:\n%s", resp.Stderr)
	}
	if !strings.Contains(resp.Stderr, "--fzf") || !strings.Contains(resp.Stderr, "--list-dirs") {
		t.Fatalf("stderr should mention --fzf and --list-dirs:\n%s", resp.Stderr)
	}
}
```
