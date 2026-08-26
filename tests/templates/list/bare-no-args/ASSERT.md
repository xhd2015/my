## Expected

- Exit 0.
- Lists both `.md` paths; footer `2 templates`; not help.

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
	if strings.Contains(strings.ToLower(resp.Stdout), "usage:") {
		t.Fatalf("printed help:\n%s", resp.Stdout)
	}
	for _, name := range []string{"brainstorm-sink.md", "plain.md"} {
		want := filepath.Join(req.TemplateRootA, name)
		if !strings.Contains(resp.Stdout, want) && !strings.Contains(resp.Stdout, displayPath(want)) {
			t.Fatalf("missing %q:\n%s", want, resp.Stdout)
		}
	}
	if !strings.Contains(resp.Stdout, "2 templates") {
		t.Fatalf("missing footer:\n%s", resp.Stdout)
	}
}
```
