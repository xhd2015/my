## Expected

- Exit 0.
- First line equals `TildeHome(join(SkillDir, "SKILL.md"))`.
- First line is not `$X…`.
- Trailing newline present.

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
	want := displayPath(skillMD(req.SkillDir))
	lines := strings.Split(resp.Stdout, "\n")
	if len(lines) < 1 || lines[0] != want {
		got := ""
		if len(lines) > 0 {
			got = lines[0]
		}
		t.Fatalf("first line = %q want %q\nfull:\n%s", got, want, resp.Stdout)
	}
	if strings.HasPrefix(lines[0], "$X") || strings.Contains(lines[0], "$X/") {
		t.Fatalf("--expand-env first line must not use $X: %q", lines[0])
	}
	envForm := displayPathFrom(skillMD(req.SkillDir), req.DisplayEnv)
	if lines[0] == envForm && strings.HasPrefix(envForm, "$X") {
		t.Fatalf("first line is env-short form under --expand-env: %q", lines[0])
	}
	if !strings.HasSuffix(resp.Stdout, "\n") {
		t.Fatal("stdout must end with trailing newline")
	}
}
```
