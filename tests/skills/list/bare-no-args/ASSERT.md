## Expected

- Exit 0.
- Stdout lists skill-a and skill-b (same as multi-root `--list`).
- SOURCE column shows `dir`.
- Paths reference skill directories under the roots.
- Does not print Usage/help.

## Side Effects

- None.

## Errors

- None.

## Exit Code

- `0`

```go
import (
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
	if resp.ExitCode != 0 {
		t.Fatalf("exit = %d stderr=%q", resp.ExitCode, resp.Stderr)
	}
	out := resp.Stdout
	if strings.Contains(strings.ToLower(out), "usage:") {
		t.Fatalf("bare skills printed help, want list:\n%s", out)
	}
	for _, name := range []string{"skill-a", "skill-b"} {
		if !strings.Contains(out, name) {
			t.Fatalf("stdout missing %q:\n%s", name, out)
		}
	}
	if !strings.Contains(out, "dir") {
		t.Fatalf("stdout missing SOURCE dir:\n%s", out)
	}
	skillA := filepath.Join(req.SkillRootA, "skill-a")
	if !strings.Contains(out, displayPath(skillA)) &&
		!strings.Contains(out, displayPath(req.SkillRootA)) {
		t.Fatalf("stdout missing skill display path under root A:\n%s", out)
	}
}

```
