## Expected

- Exit 1.
- Stderr: `error: fzf not found` and the install hint (same as `--fzf`).
- `.bash_profile` bytes unchanged.
- RunFZF not invoked.

## Errors

- Fatal: fzf missing.

## Exit Code

- `1`

```go
import (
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
error: fzf not found
hint: install fzf \(https://github\.com/junegunn/fzf\)
`)
	assertRcUnchanged(t, req, resp)
	assertNoFzfRun(t, resp)
}
```
