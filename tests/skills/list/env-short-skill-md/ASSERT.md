## Expected

- Exit 0.
- Stdout line is `$X/…/env-skill/SKILL.md` (ShortEnvFrom with DisplayEnv).
- No NAME/SOURCE table. Stdout does **not** contain the absolute env prefix.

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
	assertListPathsOnly(t, resp.Stdout)
	want := displayPathFrom(skillMD(req.SkillDir), req.DisplayEnv)
	if !strings.HasPrefix(want, "$X") {
		t.Fatalf("expected $X display form for fixture, got %q (prefix=%q)", want, req.EnvPrefix)
	}
	if !strings.Contains(want, "SKILL.md") {
		t.Fatalf("PATH must end with SKILL.md, got %q", want)
	}
	if !strings.Contains(resp.Stdout, want) {
		t.Fatalf("stdout missing env-short skill file path %q:\n%s", want, resp.Stdout)
	}
	if strings.Contains(resp.Stdout, req.EnvPrefix) {
		t.Fatalf("stdout still has absolute env prefix %q:\n%s", req.EnvPrefix, resp.Stdout)
	}
}
```
