## Expected

- Exit 0.
- Stdout `already linked:` with dest and source paths.
- PostListing equals PreListing.

## Side Effects

- No filesystem change under dest dir.

## Errors

- None.

## Exit Code

- `0`

```go
import (
	"path/filepath"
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
	if !strings.Contains(resp.Stdout, "already linked:") {
		t.Fatalf("stdout:\n%s", resp.Stdout)
	}
	dest := filepath.Join(req.HomeDir, ".agents", "skills", req.SkillName, "SKILL.md")
	if !strings.Contains(resp.Stdout, dest) {
		t.Fatalf("stdout missing dest:\n%s", resp.Stdout)
	}
	if !reflect.DeepEqual(resp.PostListing, req.PreListing) {
		t.Fatalf("FS changed:\n pre=%v\npost=%v", req.PreListing, resp.PostListing)
	}
}
```
