## Expected

- Exit 0.
- Stdout has path and frontmatter including name: hdr.
- Stdout does not include BODY_SHOULD_NOT_APPEAR.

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
		t.Fatalf("exit=%d stderr=%q", resp.ExitCode, resp.Stderr)
	}
	if !strings.Contains(resp.Stdout, displayPath(req.SkillDir)) {
		t.Fatalf("path missing display %q:\n%s", displayPath(req.SkillDir), resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, "name: hdr") {
		t.Fatalf("frontmatter missing:\n%s", resp.Stdout)
	}
	if strings.Contains(resp.Stdout, "BODY_SHOULD_NOT_APPEAR") {
		t.Fatalf("body should not appear with --header:\n%s", resp.Stdout)
	}
}

```
