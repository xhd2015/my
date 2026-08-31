## Expected

- Exit 1.
- Stderr `error: destination exists and is not a symlink`.
- Dest remains a regular file (not replaced).

## Side Effects

- Dest file unchanged.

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
	if !strings.Contains(resp.Stderr, "error: destination exists and is not a symlink") {
		t.Fatalf("stderr:\n%s", resp.Stderr)
	}
	dest := filepath.Join(req.HomeDir, ".agents", "skills", req.SkillName, "SKILL.md")
	fi, err := os.Lstat(dest)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		t.Fatal("dest was replaced with symlink")
	}
}
```
