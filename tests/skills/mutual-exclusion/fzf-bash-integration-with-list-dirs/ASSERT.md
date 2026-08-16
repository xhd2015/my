## Expected

- Exit non-zero.
- Stderr mentions `error:`, `--list-dirs`, and `--fzf` or `--bash-integration`.
- Rc file bytes unchanged.
- RunFZF not invoked.

## Errors

- Mutual exclusion.

## Exit Code

- `1`

```go
import (
	"bytes"
	"strings"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Assert(t *testing.T, d *session.Doctest, req *Request, resp *Response, err error) {
	_ = d
	if err != nil {
		t.Fatal(err)
	}
	if resp.ExitCode == 0 {
		t.Fatal("want non-zero for --fzf --bash-integration with --list-dirs")
	}
	if !strings.Contains(resp.Stderr, "error:") {
		t.Fatalf("stderr:\n%s", resp.Stderr)
	}
	if !strings.Contains(resp.Stderr, "--list-dirs") {
		t.Fatalf("stderr should mention --list-dirs:\n%s", resp.Stderr)
	}
	if !strings.Contains(resp.Stderr, "--fzf") && !strings.Contains(resp.Stderr, "--bash-integration") {
		t.Fatalf("stderr should mention --fzf or --bash-integration:\n%s", resp.Stderr)
	}
	if !bytes.Equal(resp.RcBytes, req.PreRcBytes) {
		t.Fatalf("rc mutated:\n got %q\nwant %q", resp.RcBytes, req.PreRcBytes)
	}
	if len(resp.FzfLines) != 0 {
		t.Fatalf("RunFZF must not run; lines=%v", resp.FzfLines)
	}
}
```
