## Expected

- Exit 0.
- Stdout includes root path and note.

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
	if err != nil {
		t.Fatal(err)
	}
	if resp.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%q", resp.ExitCode, resp.Stderr)
	}
	if !strings.Contains(resp.Stdout, req.TemplateRootA) && !strings.Contains(resp.Stdout, displayPath(req.TemplateRootA)) {
		t.Fatalf("missing root path:\n%s", resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, req.Note) {
		t.Fatalf("missing note:\n%s", resp.Stdout)
	}
}
```
