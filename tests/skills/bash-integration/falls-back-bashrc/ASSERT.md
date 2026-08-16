## Expected

- Exit 0.
- Stdout: `installed bash integration in <abs>` plus source hint.
- Marked block appended to `.bashrc`.
- `.bash_profile` is not created.
- RunFZF not invoked.

## Side Effects

- Writes `$HomeDir/.bashrc` only.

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
	if !strings.Contains(body, "export HISTCONTROL=ignoredups") {
		t.Fatalf("lost existing .bashrc content:\n%s", body)
	}
	assertSnippet(t, body)
	assertNoFzfRun(t, resp)
	if _, statErr := os.Stat(homeFile(req, ".bash_profile")); !os.IsNotExist(statErr) {
		t.Fatalf("must not create .bash_profile: %v", statErr)
	}
}
```
