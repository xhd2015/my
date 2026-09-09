## Expected

- Exit 0.
- Stdout: `installed bash integration in <abs>` plus source hint.
- `.bash_profile` keeps `export FOO=1`, then a newline, then one marked block (`$-` / `*i*` guard, `bind`, CSI Ctrl+; sequences, `my skills --fzf`, `READLINE_POINT`).
- `.bashrc` bytes unchanged (`export BAR=2\n`).
- RunFZF not invoked.

## Side Effects

- Appends to `.bash_profile` only.

## Errors

- None.

## Exit Code

- `0`

```go
import (
	"fmt"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/xhd2015/doctest/assert"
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
	quoted := regexp.QuoteMeta(req.RcPath)
	assert.Output(t, resp.Stdout, fmt.Sprintf(`---
version: 3
---
installed bash integration in %s
hint: source %s  # or open a new shell
`, quoted, quoted))
	if resp.Stderr != "" {
		t.Fatalf("stderr=%q", resp.Stderr)
	}
	body := string(resp.RcBytes)
	if !strings.HasPrefix(body, "export FOO=1\n"+bashFzfStart) {
		t.Fatalf("want existing content + newline + start marker, got:\n%s", body)
	}
	start, end := countMarkers(body)
	if start != 1 || end != 1 {
		t.Fatalf("markers start=%d end=%d want 1/1", start, end)
	}
	assertSnippet(t, body)
	assertNoFzfRun(t, resp)
	bashrc, readErr := os.ReadFile(req.OtherRcPath)
	if readErr != nil {
		t.Fatal(readErr)
	}
	if string(bashrc) != "export BAR=2\n" {
		t.Fatalf(".bashrc mutated: %q", bashrc)
	}
}
```
