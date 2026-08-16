## Expected

- Exit 1.
- Stderr has `error:` and mentions both `--expand-env` and `--bash-integration`.
- HomeDir has no rc files.
- RunFZF not invoked.

## Errors

- Unused display flag with installer.

## Exit Code

- `1`

```go
import (
	"os"
	"strings"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Assert(t *testing.T, d *session.Doctest, req *Request, resp *Response, err error) {
	_ = d
	if err != nil {
		t.Fatal(err)
	}
	if resp.ExitCode != 1 {
		t.Fatalf("exit=%d want 1 stderr=%q", resp.ExitCode, resp.Stderr)
	}
	if !strings.Contains(resp.Stderr, "error:") {
		t.Fatalf("stderr:\n%s", resp.Stderr)
	}
	if !strings.Contains(resp.Stderr, "--expand-env") {
		t.Fatalf("stderr should mention --expand-env:\n%s", resp.Stderr)
	}
	if !strings.Contains(resp.Stderr, "--bash-integration") {
		t.Fatalf("stderr should mention --bash-integration:\n%s", resp.Stderr)
	}
	assertNoFzfRun(t, resp)
	ents, readErr := os.ReadDir(req.HomeDir)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if len(ents) != 0 {
		t.Fatalf("HomeDir mutated: %v", ents)
	}
}
```
