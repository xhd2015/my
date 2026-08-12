## Expected

- Exit 0.
- points[name].path is new path B.
- Stdout pointed message with B.

## Side Effects

- None.

## Errors

- None.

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
	f, err := parseSkillsJSON(resp.SkillsJSON)
	if err != nil {
		t.Fatal(err)
	}
	if f.Points[req.SkillName].Path != req.ToDir {
		t.Fatalf("path = %q want %q", f.Points[req.SkillName].Path, req.ToDir)
	}
	if !strings.Contains(resp.Stdout, displayPath(req.ToDir)) {
		t.Fatalf("stdout missing display path %q:\n%s", displayPath(req.ToDir), resp.Stdout)
	}
}

```
