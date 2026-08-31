## Expected

- Exit 1.
- Stderr `error: destination already linked elsewhere`.
- Readlink still points at OtherDir.

## Side Effects

- Dest symlink unchanged.

## Errors

- Conflict.

## Exit Code

- `1`

```go
import (
	"os"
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
	if resp.ExitCode != 1 {
		t.Fatalf("exit=%d want 1", resp.ExitCode)
	}
	if !strings.Contains(resp.Stderr, "error: destination already linked elsewhere") {
		t.Fatalf("stderr:\n%s", resp.Stderr)
	}
	dest := filepath.Join(req.HomeDir, ".agents", "skills", req.SkillName, "SKILL.md")
	got, err := os.Readlink(dest)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Clean(got) != filepath.Clean(req.OtherDir) {
		t.Fatalf("readlink=%q want %q", got, req.OtherDir)
	}
}
```
