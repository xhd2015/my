## Expected

- Exit 0.
- First line equals `$X/…/SKILL.md` from ShortEnvFrom.
- Stdout does not contain absolute env prefix on the first line.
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
	want := displayPathFrom(skillMD(req.SkillDir), req.DisplayEnv)
	if !strings.HasPrefix(want, "$X") {
		t.Fatalf("expected $X form, got %q", want)
	}
	lines := strings.Split(resp.Stdout, "\n")
	got := ""
	if len(lines) > 0 {
		got = lines[0]
	}
	if got != want {
		t.Fatalf("first line = %q want %q\nfull:\n%s", got, want, resp.Stdout)
	}
	if strings.Contains(got, req.EnvPrefix) {
		t.Fatalf("first line still has abs prefix %q: %q", req.EnvPrefix, got)
	}
	if !strings.HasSuffix(resp.Stdout, "\n") {
		t.Fatal("stdout must end with trailing newline")
	}
}
```
