## Expected

- Exit 0 (points alone suffice — not the empty error).
- Stdout lists the pointed skill **file** display path (no SOURCE column).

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
		t.Fatalf("exit = %d want 0 stderr=%q stdout=%q", resp.ExitCode, resp.Stderr, resp.Stdout)
	}
	assertListPathsOnly(t, resp.Stdout)
	wantMD := displayPath(skillMD(req.SkillDir))
	if !strings.Contains(resp.Stdout, wantMD) {
		t.Fatalf("missing skill file display path %q:\n%s", wantMD, resp.Stdout)
	}
}

```
