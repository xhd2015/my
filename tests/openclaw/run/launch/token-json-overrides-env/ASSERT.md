## Expected

- Exit code `0`.
- Stub env uses `OPENCLAW_GATEWAY_TOKEN=json-wins-token`, not the `.env` value.

## Side Effects

- Json token precedence enforced.

## Errors

- None.

## Exit Code

- `0`

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Assert(t *testing.T, d *session.Doctest, req *Request, resp *Response, err error) {
	if err != nil {
		t.Fatal(err)
	}
	if resp.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0", resp.ExitCode)
	}
	if !openclawCallsContain(resp.OpenClawCalls, "OPENCLAW_GATEWAY_TOKEN=json-wins-token") {
		t.Fatalf("openclaw missing json-preferred token:\n%v", resp.OpenClawCalls)
	}
	if openclawCallsContain(resp.OpenClawCalls, "OPENCLAW_GATEWAY_TOKEN=env-loses-token") {
		t.Fatalf("openclaw should not use env token when json token exists:\n%v", resp.OpenClawCalls)
	}
}
```
