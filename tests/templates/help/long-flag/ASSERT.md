## Expected

- Exit 0.
- Usage mentions `--list`, `--add-dir`, `--fzf`, `--expand-env`, `templates.json`.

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
	_ = req
	if err != nil {
		t.Fatal(err)
	}
	if resp.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%q", resp.ExitCode, resp.Stderr)
	}
	out := strings.ToLower(resp.Stdout)
	for _, needle := range []string{"--list", "--add-dir", "--fzf", "--expand-env", "templates.json"} {
		if !strings.Contains(out, needle) {
			t.Fatalf("usage missing %q:\n%s", needle, resp.Stdout)
		}
	}
}
```
