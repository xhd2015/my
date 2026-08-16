## Expected

- Exit 0.
- Stdout lists skill-a and skill-b skill-file paths (same as multi-root `--list`).
- No NAME/SOURCE table header.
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
	assertListPathsOnly(t, out)
	for _, name := range []string{"skill-a", "skill-b"} {
		if !strings.Contains(out, name) {
			t.Fatalf("stdout missing %q:\n%s", name, out)
		}
	}
	skillA := filepath.Join(req.SkillRootA, "skill-a")
	wantMD := displayPath(skillMD(skillA))
	if !strings.Contains(out, wantMD) {
		t.Fatalf("stdout missing skill file display path %q:\n%s", wantMD, out)
	}
}

```
