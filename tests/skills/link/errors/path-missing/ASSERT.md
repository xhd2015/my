## Expected

- Exit 1.
- Stderr `error: path not found`.

## Side Effects

- No agents skill created.

## Errors

- Path missing.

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
	_ = req
	if err != nil {
		t.Fatal(err)
	}
	if resp.ExitCode != 1 {
		t.Fatalf("exit=%d want 1", resp.ExitCode)
	}
	if !strings.Contains(resp.Stderr, "error: path not found") {
		t.Fatalf("stderr:\n%s", resp.Stderr)
	}
	agents := filepath.Join(req.HomeDir, ".agents", "skills", req.SkillName)
	if _, err := os.Stat(agents); !os.IsNotExist(err) {
		t.Fatalf("agents skill should not exist: %v", err)
	}
}
```
