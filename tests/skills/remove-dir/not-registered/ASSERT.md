## Expected

- Exit 1.
- Stderr contains `error: skill dir not registered:` and path.

## Side Effects

- None.

## Errors

- Not registered.

## Exit Code

- `1`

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
	if resp.ExitCode == 0 {
		t.Fatal("want non-zero")
	}
	if !strings.Contains(resp.Stderr, "error: skill dir not registered:") {
		t.Fatalf("stderr:\n%s", resp.Stderr)
	}
	if !strings.Contains(resp.Stderr, displayPath(req.SkillRootA)) {
		t.Fatalf("stderr missing display path %q:\n%s", displayPath(req.SkillRootA), resp.Stderr)
	}
}

```
