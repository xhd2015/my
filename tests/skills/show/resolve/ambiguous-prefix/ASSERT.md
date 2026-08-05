## Expected

- Exit non-zero.
- Stderr error; mentions both cool-a and cool-b candidates.

## Side Effects

- None.

## Errors

- Ambiguous.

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
		t.Fatal("want non-zero")
	}
	combined := resp.Stderr + resp.Stdout
	if !strings.Contains(combined, "cool-a") || !strings.Contains(combined, "cool-b") {
		t.Fatalf("candidates not listed:\n%s", combined)
	}
	if !strings.Contains(resp.Stderr, "error:") {
		t.Fatalf("stderr missing error:\n%s", resp.Stderr)
	}
}

```
