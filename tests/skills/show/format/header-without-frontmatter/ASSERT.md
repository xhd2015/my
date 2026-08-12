## Expected

- Exit 0.
- Stderr contains `warning: no YAML frontmatter`.
- Stdout contains path; may be path + blank only.

## Side Effects

- None.

## Errors

- Non-fatal warning.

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
	if !strings.Contains(resp.Stderr, "warning: no YAML frontmatter") {
		t.Fatalf("stderr missing warning:\n%s", resp.Stderr)
	}
	if !strings.Contains(resp.Stdout, displayPath(req.SkillDir)) {
		t.Fatalf("stdout missing display path %q:\n%s", displayPath(req.SkillDir), resp.Stdout)
	}
}

```
