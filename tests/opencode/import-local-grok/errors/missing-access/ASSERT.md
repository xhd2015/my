## Expected

- Non-zero exit.
- Error mentions missing access token.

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
	if !strings.Contains(combined, "access") {
		t.Fatalf("expected access token error, got %q %q", resp.Stdout, resp.Stderr)
	}
}
```