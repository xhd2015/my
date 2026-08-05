# Scenario

**Feature**: point outside any skill_dir works; subsequent show uses the point

```
# external skill not under any registered root
skills.Run([name, --point-to, ext]) -> points[name]
skills.Run([name]) -> SKILL.md path + EXTERNAL_BODY
```

## Preconditions

- External skill directory with `SKILL.md` not under any `skill_dirs` entry.
- `skill_dirs` remains empty; only `points` associates the name.

## Steps

1. Create external skill dir with body `EXTERNAL_BODY`.
2. First invocation: `--point-to` that dir under name `external-alias`.
3. Second invocation: show `external-alias` (no skill roots registered).

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	dir := filepath.Join(t.TempDir(), "totally-external")
	if err := writeSkillDir(dir, "EXTERNAL_BODY\n"); err != nil {
		return err
	}
	req.ToDir = mustAbs(dir)
	req.SkillDir = req.ToDir
	req.SkillName = "external-alias"
	req.Args = []string{req.SkillName, "--point-to", req.ToDir}
	req.SecondArgs = []string{req.SkillName}
	return nil
}
```
