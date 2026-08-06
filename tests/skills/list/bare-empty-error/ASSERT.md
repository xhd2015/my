## Expected

- Exit 1.
- Stderr contains `error: no skill dirs registered`.
- Stderr or stdout hints `my skills --add-dir`.
- Does not print Usage/help as the primary outcome.

## Side Effects

- None.

## Errors

- Fatal empty registry.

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
	_ = req
	if err != nil {
		t.Fatal(err)
	}
	if resp.ExitCode == 0 {
		t.Fatalf("want non-zero exit, got 0 stdout=%q", resp.Stdout)
	}
	if !strings.Contains(resp.Stderr, "error: no skill dirs registered") {
		t.Fatalf("stderr missing empty error:\n%s", resp.Stderr)
	}
	combined := resp.Stderr + resp.Stdout
	if !strings.Contains(combined, "--add-dir") {
		t.Fatalf("missing add-dir hint:\n%s", combined)
	}
	if strings.Contains(strings.ToLower(resp.Stdout), "usage:") {
		t.Fatalf("bare empty printed help instead of list error:\n%s", resp.Stdout)
	}
}

```
