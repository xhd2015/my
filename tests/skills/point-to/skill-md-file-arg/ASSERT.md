## Expected

- Exit 0.
- points[name].path is parent skill directory (not the file path).

## Side Effects

- None.

## Errors

- None.

## Exit Code

- `0`

```go
import (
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
	f, err := parseSkillsJSON(resp.SkillsJSON)
	if err != nil {
		t.Fatal(err)
	}
	p := f.Points[req.SkillName]
	if p.Path != req.SkillDir {
		t.Fatalf("stored path = %q want skill dir %q", p.Path, req.SkillDir)
	}
}

```
