## Expected

- Exit 0.
- Stdout contains pointed name with SOURCE `point`.
- Stdout contains discovered `from-dir` with SOURCE `dir`.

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
	if !strings.Contains(resp.Stdout, req.SkillName) {
		t.Fatalf("missing point name:\n%s", resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, "point") {
		t.Fatalf("missing SOURCE point:\n%s", resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, "from-dir") {
		t.Fatalf("missing dir skill:\n%s", resp.Stdout)
	}
}

```
