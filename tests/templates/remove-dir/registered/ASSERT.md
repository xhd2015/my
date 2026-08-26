## Expected

- Exit 0.
- Stdout `removed template dir:`.
- templates.json has empty template_dirs.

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
	_ = req
	if err != nil {
		t.Fatal(err)
	}
	if resp.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%q", resp.ExitCode, resp.Stderr)
	}
	if !strings.Contains(resp.Stdout, "removed template dir:") {
		t.Fatalf("stdout=%q", resp.Stdout)
	}
	f, err := parseTemplatesJSON(resp.TemplatesJSON)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.TemplateDirs) != 0 {
		t.Fatalf("still registered: %s", resp.TemplatesJSON)
	}
}
```
