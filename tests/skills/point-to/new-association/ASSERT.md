## Expected

- Exit 0.
- Stdout `pointed consolidate -> <display path>` (`pathfmt.TildeHome`).
- points[consolidate].path is abs skill dir (config stays absolute).
- added_at non-empty.

## Side Effects

- skills.json created/updated; no body dump on stdout.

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
	if !strings.Contains(resp.Stdout, "pointed") || !strings.Contains(resp.Stdout, req.SkillName) {
		t.Fatalf("stdout:\n%s", resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, displayPath(req.ToDir)) {
		t.Fatalf("stdout missing display path %q:\n%s", displayPath(req.ToDir), resp.Stdout)
	}
	// should not dump skill body
	if strings.Contains(resp.Stdout, "---\nname:") {
		t.Fatalf("point-to must not print skill body:\n%s", resp.Stdout)
	}
	f, err := parseSkillsJSON(resp.SkillsJSON)
	if err != nil {
		t.Fatal(err)
	}
	p, ok := f.Points[req.SkillName]
	if !ok {
		t.Fatalf("points missing %q: %+v", req.SkillName, f.Points)
	}
	if p.Path != req.ToDir {
		t.Fatalf("path = %q want %q", p.Path, req.ToDir)
	}
	if strings.TrimSpace(p.AddedAt) == "" {
		t.Fatal("added_at empty")
	}
}

```
