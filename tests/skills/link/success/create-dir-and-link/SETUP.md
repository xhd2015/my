# Scenario

**Feature**: SKILL.md file arg; create agents dir + symlink

```
link …/choose-correct-go-version/SKILL.md -> linked ~/.agents/skills/…/SKILL.md
```

## Preconditions

- Source skill with SKILL.md; agents root absent.

## Steps

1. Args: link <abs SKILL.md>.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	dir := filepath.Join(t.TempDir(), "src", req.SkillName)
	if err := writeSkillDir(dir, "---\nname: choose-correct-go-version\n---\nbody\n"); err != nil {
		return err
	}
	req.SkillDir = mustAbs(dir)
	req.ToDir = filepath.Join(req.SkillDir, "SKILL.md")
	req.SnapshotOf = filepath.Join(req.HomeDir, ".agents", "skills")
	req.Args = []string{"link", req.ToDir}
	return nil
}
```
