## Expected

- Exit 0.
- Stdout: `updated bash integration in <abs>` plus source hint.
- File keeps `# kept-prefix` and `# kept-suffix`.
- Stale body `OLD_STALE_WIDGET` is gone.
- Exactly one start marker and one end marker; snippet needles present.
- RunFZF not invoked.

## Side Effects

- Replaces the marked span only.

## Errors

- None.

## Exit Code

- `0`

```go
import (
	"fmt"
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
updated bash integration in %s
hint: source %s  # or open a new shell
`, quoted, quoted))
	if resp.Stderr != "" {
		t.Fatalf("stderr=%q", resp.Stderr)
	}
	body := string(resp.RcBytes)
	if !strings.Contains(body, "# kept-prefix") || !strings.Contains(body, "# kept-suffix") {
		t.Fatalf("lost surrounding text:\n%s", body)
	}
	if strings.Contains(body, "OLD_STALE_WIDGET") {
		t.Fatalf("stale body still present:\n%s", body)
	}
	start, end := countMarkers(body)
	if start != 1 || end != 1 {
		t.Fatalf("markers start=%d end=%d want 1/1", start, end)
	}
	assertSnippet(t, body)
	assertNoFzfRun(t, resp)
}
```
