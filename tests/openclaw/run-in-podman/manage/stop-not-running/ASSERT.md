## Expected

- Exit code `0`.
- Stderr warns container is not running.

## Exit Code

- `0`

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
	if resp.ExitCode != 0 {
		t.Fatalf("exit code = %d, want 0", resp.ExitCode)
	}
	if !strings.Contains(resp.Stderr, "warning:") || !strings.Contains(resp.Stderr, "not running") {
		t.Fatalf("stderr missing warning:\n%s", resp.Stderr)
	}
}
```