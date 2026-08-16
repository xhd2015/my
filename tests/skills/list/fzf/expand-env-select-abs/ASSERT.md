## Expected

- Exit 0.
- Stdout is the absolute skill file path.
- FzfLines use TildeHome/abs (no `$X`).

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
	if resp.Stdout != abs+"\n" {
		t.Fatalf("stdout=%q want abs %q", resp.Stdout, abs)
	}
	tilde := displayPath(abs)
	found := false
	for _, line := range resp.FzfLines {
		if strings.Contains(line, "$X") {
			t.Fatalf("expand-env fzf line must not be $X: %q", line)
		}
		if line == tilde {
			found = true
		}
	}
	if !found {
		t.Fatalf("fzf lines missing %q: %v", tilde, resp.FzfLines)
	}
}
```
