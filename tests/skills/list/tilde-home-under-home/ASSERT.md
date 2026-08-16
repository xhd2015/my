## Expected

- Exit 0.
- Stdout lists `pathfmt.TildeHome(join(skillDir, "SKILL.md"))` (`~/…/SKILL.md`).
- No NAME/SOURCE table header.
- Display path token does **not** start with the absolute home prefix.
- `skills.json` still stores the absolute skill root path.

## Side Effects

- None (fixture cleaned via `t.Cleanup`).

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
		t.Fatalf("exit=%d stderr=%q", resp.ExitCode, resp.Stderr)
	}
	assertListPathsOnly(t, resp.Stdout)

	wantDisp := displayPath(skillMD(req.SkillDir))
	if !strings.HasPrefix(wantDisp, "~") {
		t.Fatalf("fixture not under home: displayPath(%q)=%q", skillMD(req.SkillDir), wantDisp)
	}
	if !strings.Contains(wantDisp, "SKILL.md") {
		t.Fatalf("PATH must be skill file, got %q", wantDisp)
	}
	if !strings.Contains(resp.Stdout, wantDisp) {
		t.Fatalf("stdout missing tilde skill-file display path %q:\n%s", wantDisp, resp.Stdout)
	}

	home, err := os.UserHomeDir()
	if err != nil {
		t.Fatal(err)
	}
	// PATH display must not emit the absolute home-prefixed skill file path.
	absMD := skillMD(req.SkillDir)
	if strings.Contains(resp.Stdout, absMD) {
		t.Fatalf("stdout still has absolute under-home skill file %q (want %q):\n%s", absMD, wantDisp, resp.Stdout)
	}
	if strings.HasPrefix(wantDisp, home) {
		t.Fatalf("displayPath must not start with home %q: %q", home, wantDisp)
	}

	// Config storage remains absolute
	f, err := parseSkillsJSON(resp.SkillsJSON)
	if err != nil {
		t.Fatal(err)
	}
	if len(f.SkillDirs) != 1 {
		t.Fatalf("skill_dirs count = %d want 1", len(f.SkillDirs))
	}
	if f.SkillDirs[0].Path != req.SkillRootA {
		t.Fatalf("config path = %q want absolute %q", f.SkillDirs[0].Path, req.SkillRootA)
	}
	if strings.HasPrefix(f.SkillDirs[0].Path, "~") {
		t.Fatalf("config must store absolute path, got %q", f.SkillDirs[0].Path)
	}
}
```
