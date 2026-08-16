## Expected

- Exit 0 (stdout TTY is not required).
- Stdout is the absolute skill file path (one line).
- Stderr does not mention stdout-not-a-tty.
- RunFZF is invoked (`FzfLines` non-empty).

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
		t.Fatalf("exit=%d want 0 stderr=%q", resp.ExitCode, resp.Stderr)
	}
	if strings.Contains(resp.Stderr, "stdout is not a tty") {
		t.Fatalf("stdout TTY must not be required:\n%s", resp.Stderr)
	}
	abs := skillMD(req.SkillDir)
	wantOut := abs + "\n"
	if resp.Stdout != wantOut {
		t.Fatalf("stdout=%q want %q", resp.Stdout, wantOut)
	}
	if len(resp.FzfLines) == 0 {
		t.Fatal("RunFZF must run when stdout is not a tty")
	}
}
```
