## Expected

- Exit 0.
- Stderr warning for missing root; stdout lists ok.md.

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
	if !strings.Contains(resp.Stderr, "warning: template dir missing:") {
		t.Fatalf("stderr=%q", resp.Stderr)
	}
	want := filepath.Join(req.TemplateRootA, "ok.md")
	if !strings.Contains(resp.Stdout, want) && !strings.Contains(resp.Stdout, displayPath(want)) {
		t.Fatalf("missing ok.md:\n%s", resp.Stdout)
	}
}
```
