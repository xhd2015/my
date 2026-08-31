## Expected

- Exit code 0.
- Stdout usage mentions `--list`, `--add-dir`, `--point-to`, `--expand-env`, `--fzf`, `--bash-integration`, `link`, `--dry-run`, `--color`, and `--no-color`.

## Side Effects

- No skills.json required.

## Errors

- None.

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
		t.Fatalf("exit = %d, want 0\nstdout=%q\nstderr=%q", resp.ExitCode, resp.Stdout, resp.Stderr)
	}
	out := strings.ToLower(resp.Stdout + "\n" + resp.Stderr)
	for _, needle := range []string{"--list", "--add-dir", "--point-to", "--expand-env", "--fzf", "--bash-integration", "link", "--dry-run", "--color", "--no-color"} {
		if !strings.Contains(out, needle) {
			t.Fatalf("usage missing %q:\n%s", needle, resp.Stdout)
		}
	}
}

```
