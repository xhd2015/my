## Expected

- Exit 0.
- Stderr `warning: already pointed:` including name and path.

## Side Effects

- Point entry unchanged.

## Errors

- Warning.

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
		t.Fatalf("exit=%d", resp.ExitCode)
	}
	if !strings.Contains(resp.Stderr, "warning: already pointed:") {
		t.Fatalf("stderr:\n%s", resp.Stderr)
	}
	if !strings.Contains(resp.Stderr, req.SkillName) {
		t.Fatalf("warning should include name:\n%s", resp.Stderr)
	}
}

```
