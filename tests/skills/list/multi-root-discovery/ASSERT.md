## Expected

- Exit 0.
- Stdout lists skill-a and skill-b skill-file paths (`…/skill-a/SKILL.md`).
- No NAME/SOURCE table header.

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
	assertListPathsOnly(t, resp.Stdout)
	for _, name := range []string{"skill-a", "skill-b"} {
		if !strings.Contains(resp.Stdout, name) {
			t.Fatalf("stdout missing %q:\n%s", name, resp.Stdout)
		}
	}
	skillA := filepath.Join(req.SkillRootA, "skill-a")
	wantMD := displayPath(skillMD(skillA))
	if !strings.Contains(resp.Stdout, wantMD) {
		t.Fatalf("stdout missing skill file display path %q:\n%s", wantMD, resp.Stdout)
	}
	if !strings.Contains(wantMD, "SKILL.md") {
		t.Fatalf("test bug: expected SKILL.md in display path, got %q", wantMD)
	}
}

```
