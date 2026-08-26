## Expected

- Exit 0.
- Stdout `added template dir:`.
- templates.json contains absolute path and note.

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
	if !strings.Contains(resp.Stdout, "added template dir:") {
		t.Fatalf("stdout=%q", resp.Stdout)
	}
	f, err := parseTemplatesJSON(resp.TemplatesJSON)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.TemplateDirs) != 1 || f.TemplateDirs[0].Path != req.TemplateRootA {
		t.Fatalf("json=%s", resp.TemplatesJSON)
	}
	if f.TemplateDirs[0].Note != req.Note {
		t.Fatalf("note=%q", f.TemplateDirs[0].Note)
	}
}
```
