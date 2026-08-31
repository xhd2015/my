## Expected

- Exit 0.
- Stdout `linked <dest> -> <src>` with absolute dest under HomeDir and abs source SKILL.md.
- Dest is a symlink to source SKILL.md.
- Parent dir created under `$HomeDir/.agents/skills/<name>/`.

## Side Effects

- Symlink created; skills.json unchanged / unused.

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
	dest := filepath.Join(req.HomeDir, ".agents", "skills", req.SkillName, "SKILL.md")
	if !strings.Contains(resp.Stdout, "linked") {
		t.Fatalf("stdout:\n%s", resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, dest) {
		t.Fatalf("stdout missing dest %q:\n%s", dest, resp.Stdout)
	}
	if !strings.Contains(resp.Stdout, req.ToDir) {
		t.Fatalf("stdout missing src %q:\n%s", req.ToDir, resp.Stdout)
	}
	fi, err := os.Lstat(dest)
	if err != nil {
		t.Fatal(err)
	}
	if fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("dest not symlink: %s", dest)
	}
	got, err := os.Readlink(dest)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Clean(got) != filepath.Clean(req.ToDir) {
		t.Fatalf("readlink=%q want %q", got, req.ToDir)
	}
}
```
