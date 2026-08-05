## Expected

- Exit 0.
- PostListing equals PreListing (no new files, dirs, or symlinks under TO-DIR).
- Config has points entry.

## Side Effects

- Only skills.json under ConfigDir changes — not TO-DIR.

## Errors

- None.

## Exit Code

- `0`

```go
import (
	"reflect"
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
	if !reflect.DeepEqual(req.PreListing, resp.PostListing) {
		t.Fatalf("TO-DIR filesystem changed!\nbefore=%v\nafter=%v", req.PreListing, resp.PostListing)
	}
	// extra hard check: no symlink entries appeared
	for _, e := range resp.PostListing {
		if strings.HasSuffix(e, " ->") {
			t.Fatalf("symlink created under TO-DIR: %s", e)
		}
	}
	f, err := parseSkillsJSON(resp.SkillsJSON)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := f.Points[req.SkillName]; !ok {
		t.Fatal("expected points entry")
	}
}

```
