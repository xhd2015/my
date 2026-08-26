## Expected

- Exit 0.
- Lists a.md and b.md only (not nested/ignored.md).
- Footer `2 templates`.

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
	for _, name := range []string{"a.md", "b.md"} {
		want := filepath.Join(req.TemplateRootA, name)
		if !strings.Contains(resp.Stdout, want) && !strings.Contains(resp.Stdout, displayPath(want)) {
			t.Fatalf("missing %q:\n%s", want, resp.Stdout)
		}
	}
	if strings.Contains(resp.Stdout, "ignored.md") {
		t.Fatalf("nested file must not appear:\n%s", resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, "2 templates") {
		t.Fatalf("footer:\n%s", resp.Stdout)
	}
}
```
