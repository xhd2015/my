## Expected

- Non-zero exit.
- Error indicates no OIDC / usable grok entry.

## Exit Code

- Non-zero

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

import "strings"

func Assert(t *testing.T, d *session.Doctest, req *Request, resp *Response, err error) {
	_ = d
	if err != nil {
		t.Fatal(err)
	}
	assertErrorResponse(t, resp)
	combined := strings.ToLower(resp.Stdout + resp.Stderr)
	if !strings.Contains(combined, "oidc") && !strings.Contains(combined, "entry") {
		t.Fatalf("expected OIDC/entry error, got %q %q", resp.Stdout, resp.Stderr)
	}
}```
