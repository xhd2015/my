## Expected

- Exit 0.
- First line is template path; body includes brainstorm prompt.

## Exit Code

- `0`

```go
import (
	"path/filepath"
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
	wantPath := filepath.Join(req.TemplateRootA, "brainstorm-sink.md")
	first := resp.Stdout
	if i := strings.IndexByte(resp.Stdout, '\n'); i >= 0 {
		first = resp.Stdout[:i]
	}
	if !strings.Contains(first, wantPath) && first != displayPath(wantPath) {
		t.Fatalf("first line=%q want path %q", first, wantPath)
	}
	if !strings.Contains(resp.Stdout, "/brainstorm following SINK.md about X") {
		t.Fatalf("missing body:\n%s", resp.Stdout)
	}
}
```
