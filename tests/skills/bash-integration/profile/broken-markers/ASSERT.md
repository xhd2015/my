## Expected

- Exit 1.
- Stderr: `error: broken my skills fzf markers in <abs>`.
- File bytes unchanged.
- RunFZF not invoked.

## Errors

- Broken marker pair.

## Exit Code

- `1`

```go
import (
	"fmt"
	"regexp"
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
	quoted := regexp.QuoteMeta(req.RcPath)
	assert.Output(t, resp.Stderr, fmt.Sprintf(`---
version: 3
---
error: broken my skills fzf markers in %s
`, quoted))
	assertRcUnchanged(t, req, resp)
	assertNoFzfRun(t, resp)
}
```
