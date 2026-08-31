## Expected

- Exit 0.
- Stdout `[dry-run] skip: already linked`.
- PostListing equals PreListing.

## Side Effects

- None.

## Errors

- None.

## Exit Code

- `0`

```go
import (
	"reflect"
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
	if !strings.Contains(resp.Stdout, "[dry-run] skip: already linked") {
		t.Fatalf("stdout:\n%s", resp.Stdout)
	}
	if !reflect.DeepEqual(resp.PostListing, req.PreListing) {
		t.Fatalf("FS changed:\n pre=%v\npost=%v", req.PreListing, resp.PostListing)
	}
}
```
