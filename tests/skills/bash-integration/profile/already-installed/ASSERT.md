## Expected

- First run exit 0: `installed bash integration in <abs>` plus source hint.
- Second run exit 0: `bash integration already installed: <abs>` and **no** `hint:`.
- Rc bytes after first run equal bytes after second run.
- One start marker and one end marker.
- RunFZF not invoked.

## Side Effects

- Second run does not write the rc file.

## Errors

- None.

## Exit Code

- `0`

```go
import (
	"bytes"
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
	if resp.FirstExitCode != 0 {
		t.Fatalf("first exit=%d stderr=%q", resp.FirstExitCode, resp.FirstStderr)
	}
	if resp.ExitCode != 0 {
		t.Fatalf("second exit=%d stderr=%q", resp.ExitCode, resp.Stderr)
	}
	quoted := regexp.QuoteMeta(req.RcPath)
	assert.Output(t, resp.FirstStdout, fmt.Sprintf(`---
version: 3
---
installed bash integration in %s
hint: source %s  # or open a new shell
`, quoted, quoted))
	assert.Output(t, resp.Stdout, fmt.Sprintf(`---
version: 3
---
bash integration already installed: %s
`, quoted))
	if strings.Contains(resp.Stdout, "hint:") {
		t.Fatalf("already-installed must not print source hint:\n%s", resp.Stdout)
	}
	if len(resp.FirstRcBytes) == 0 {
		t.Fatal("first run did not write rc")
	}
	if !bytes.Equal(resp.RcBytes, resp.FirstRcBytes) {
		t.Fatalf("second run mutated rc:\n got %q\nwant %q", resp.RcBytes, resp.FirstRcBytes)
	}
	assertSnippet(t, string(resp.RcBytes))
	start, end := countMarkers(string(resp.RcBytes))
	if start != 1 || end != 1 {
		t.Fatalf("markers start=%d end=%d want 1/1", start, end)
	}
	assertNoFzfRun(t, resp)
}
```
