# Scenario

**Feature**: TO-DIR may be path to SKILL.md file — use parent dir

```
pass .../SKILL.md -> store parent skill dir
```

## Preconditions

- Skill dir with SKILL.md.

## Steps

1. --point-to path/to/SKILL.md.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	dir := filepath.Join(t.TempDir(), "skill")
	if err := writeSkillDir(dir, "# s\n"); err != nil {
		return err
	}
	req.SkillDir = mustAbs(dir)
	req.ToDir = filepath.Join(req.SkillDir, "SKILL.md")
	req.Args = []string{req.SkillName, "--point-to", req.ToDir}
	return nil
}

```
