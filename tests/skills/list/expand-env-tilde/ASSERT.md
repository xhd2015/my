## Expected

- Exit 0.
- PATH is `TildeHome(…/SKILL.md)` (absolute when outside home).
- PATH is **not** `$X…`.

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
		t.Fatalf("exit=%d stderr=%q", resp.ExitCode, resp.Stderr)
	}
	want := displayPath(skillMD(req.SkillDir)) // TildeHome / abs
	if !strings.Contains(want, "SKILL.md") {
		t.Fatalf("want SKILL.md in %q", want)
	}
	if !strings.Contains(resp.Stdout, want) {
		t.Fatalf("stdout missing expand-env skill file path %q:\n%s", want, resp.Stdout)
	}
	if strings.Contains(resp.Stdout, "$X") {
		t.Fatalf("--expand-env must not emit $X form:\n%s", resp.Stdout)
	}
	// Env-short form would look like $X/... — ensure we did not get that exclusive form only.
	envForm := displayPathFrom(skillMD(req.SkillDir), req.DisplayEnv)
	if strings.HasPrefix(envForm, "$X") && strings.Contains(resp.Stdout, envForm) {
		t.Fatalf("stdout still has env-short form %q under --expand-env:\n%s", envForm, resp.Stdout)
	}
}
```
