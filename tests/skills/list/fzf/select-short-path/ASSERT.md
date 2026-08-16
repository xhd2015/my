## Expected

- Exit 0.
- Stdout is the absolute skill file path (one line), not `$X/…`.
- FzfLines contain the `$X` display form and do **not** contain `skills`.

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
	abs := skillMD(req.SkillDir)
	wantOut := abs + "\n"
	if resp.Stdout != wantOut {
		t.Fatalf("stdout=%q want %q", resp.Stdout, wantOut)
	}
	if strings.Contains(resp.Stdout, "$X") {
		t.Fatalf("selected output must be absolute, not env-short:\n%s", resp.Stdout)
	}
	shown := displayPathFrom(abs, req.DisplayEnv)
	found := false
	for _, line := range resp.FzfLines {
		if strings.Contains(line, "skills") {
			t.Fatalf("fzf input must omit summary, got %q", line)
		}
		if line == shown {
			found = true
		}
	}
	if !found {
		t.Fatalf("fzf lines missing %q: %v", shown, resp.FzfLines)
	}
	if resp.FzfBin != "/injected/fzf" {
		t.Fatalf("FzfBin=%q", resp.FzfBin)
	}
}
```
