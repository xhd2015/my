## Expected

- Exit 1.
- Stderr: `error: --bash-integration is only valid with --fzf`.
- HomeDir has no rc files.
- RunFZF not invoked.

## Errors

- Flag only valid with `--fzf`.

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
error: --bash-integration is only valid with --fzf
`)
	assertNoFzfRun(t, resp)
	ents, readErr := os.ReadDir(req.HomeDir)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if len(ents) != 0 {
		t.Fatalf("HomeDir mutated: %v", names(ents))
	}
}

func names(ents []os.DirEntry) []string {
	out := make([]string, len(ents))
	for i, e := range ents {
		out[i] = e.Name()
	}
	return out
}
```
