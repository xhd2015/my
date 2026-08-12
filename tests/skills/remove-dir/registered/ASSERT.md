## Expected

- Exit 0.
- Stdout contains `removed skill dir:` and path.
- skill_dirs empty after.

## Side Effects

- Does not delete the filesystem directory itself.

## Errors

- None.

## Exit Code

- `0`

```go
import (
	"os"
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
		t.Fatalf("exit = %d stderr=%q", resp.ExitCode, resp.Stderr)
	}
	if !strings.Contains(resp.Stdout, "removed skill dir:") || !strings.Contains(resp.Stdout, displayPath(req.SkillRootA)) {
		t.Fatalf("stdout missing removed message or display path %q:\n%s", displayPath(req.SkillRootA), resp.Stdout)
	}
	f, err := parseSkillsJSON(resp.SkillsJSON)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.SkillDirs) != 0 {
		t.Fatalf("skill_dirs still: %+v", f.SkillDirs)
	}
	// FS dir still exists
	if st, err := os.Stat(req.SkillRootA); err != nil || !st.IsDir() {
		t.Fatalf("filesystem dir should remain: %v", err)
	}
}

```
