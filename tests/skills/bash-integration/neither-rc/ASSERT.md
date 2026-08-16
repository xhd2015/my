## Expected

- Exit 1.
- Stderr: `error: no bash rc file found (expected ~/.bash_profile or ~/.bashrc)`.
- HomeDir still has neither rc (no files created).
- RunFZF not invoked.

## Errors

- Missing bash rc.

## Exit Code

- `1`

```go
import (
	"os"
	"testing"

	"github.com/xhd2015/doctest/assert"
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
	assert.Output(t, resp.Stderr, `---
version: 3
---
error: no bash rc file found \(expected ~/.bash_profile or ~/.bashrc\)
`)
	assertNoFzfRun(t, resp)
	ents, readErr := os.ReadDir(req.HomeDir)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if len(ents) != 0 {
		t.Fatalf("HomeDir must stay empty, got %v", ents)
	}
	if _, statErr := os.Stat(homeFile(req, ".bash_profile")); !os.IsNotExist(statErr) {
		t.Fatalf(".bash_profile exists: %v", statErr)
	}
	if _, statErr := os.Stat(homeFile(req, ".bashrc")); !os.IsNotExist(statErr) {
		t.Fatalf(".bashrc exists: %v", statErr)
	}
}
```
