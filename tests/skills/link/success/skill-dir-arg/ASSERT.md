## Expected

- Exit 0.
- Symlink at `$HomeDir/.agents/skills/<name>/SKILL.md` → abs source SKILL.md.
- Stdout contains `linked`.

## Side Effects

- Agents skill dir + symlink created.

## Errors

- None.

## Exit Code

- `0`

```go
import (
	"os"
	"path/filepath"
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
	if !strings.Contains(resp.Stdout, "linked") {
		t.Fatalf("stdout:\n%s", resp.Stdout)
	}
	dest := filepath.Join(req.HomeDir, ".agents", "skills", req.SkillName, "SKILL.md")
	got, err := os.Readlink(dest)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Clean(got) != filepath.Clean(req.ToDir) {
		t.Fatalf("readlink=%q want %q", got, req.ToDir)
	}
}
```
