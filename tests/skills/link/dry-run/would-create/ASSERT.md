## Expected

- Exit 0.
- Stdout includes `[dry-run] would mkdir` and `[dry-run] would ln -s`.
- PostListing equals PreListing (no new skill dir).

## Side Effects

- None under agents skills root.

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
	if !strings.Contains(resp.Stdout, "[dry-run] would mkdir") {
		t.Fatalf("stdout missing would mkdir:\n%s", resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, "[dry-run] would ln -s") {
		t.Fatalf("stdout missing would ln -s:\n%s", resp.Stdout)
	}
	destDir := filepath.Join(req.HomeDir, ".agents", "skills", req.SkillName)
	if !strings.Contains(resp.Stdout, destDir) {
		t.Fatalf("stdout missing dest dir:\n%s", resp.Stdout)
	}
	if !reflect.DeepEqual(resp.PostListing, req.PreListing) {
		t.Fatalf("dry-run mutated FS:\n pre=%v\npost=%v", req.PreListing, resp.PostListing)
	}
}
```
