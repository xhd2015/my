## Expected

- Exit code `1`.
- Stderr mentions missing gateway token.

## Side Effects

- No `openclaw gateway` invocation recorded.

## Errors

- Token not found in json or `.env`.

## Exit Code

- `1`

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

import "strings"

func Assert(t *testing.T, d *session.Doctest, req *Request, resp *Response, err error) {
	if err != nil {
		t.Fatal(err)
	}
	if resp.ExitCode != 1 {
		t.Fatalf("exit code = %d, want 1\nstdout: %s\nstderr: %s", resp.ExitCode, resp.Stdout, resp.Stderr)
	}
	lower := strings.ToLower(resp.Stderr)
	if !strings.Contains(lower, "token") {
		t.Fatalf("stderr should mention token:\n%s", resp.Stderr)
	}
	if openclawCallsContain(resp.OpenClawCalls, "gateway") {
		t.Fatalf("openclaw gateway should not be called:\n%v", resp.OpenClawCalls)
	}
}
```
