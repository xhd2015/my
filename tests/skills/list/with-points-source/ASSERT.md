## Expected

- Exit 0.
- Stdout contains the skill file path once (dir + point to the same dir are deduped).
- No NAME/SOURCE table. Footer `1 skills`. Point alias name is not printed.

## Side Effects

- None.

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
		t.Fatalf("exit = %d stderr=%q", resp.ExitCode, resp.Stderr)
	}
	assertListPathsOnly(t, resp.Stdout)
	wantMD := displayPath(skillMD(req.SkillDir))
	if !strings.Contains(resp.Stdout, wantMD) {
		t.Fatalf("missing skill file display path %q:\n%s", wantMD, resp.Stdout)
	}
	if strings.Count(resp.Stdout, wantMD) != 1 {
		t.Fatalf("expected one path line for dir+point same file, got %d in:\n%s", strings.Count(resp.Stdout, wantMD), resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, "1 skills") {
		t.Fatalf("expected footer 1 skills:\n%s", resp.Stdout)
	}
	if strings.Contains(resp.Stdout, req.SkillName) {
		t.Fatalf("point alias %q must not appear in path-only list:\n%s", req.SkillName, resp.Stdout)
	}
}

```
