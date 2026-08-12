# Scenario

**Feature**: new point association

```
pointed <name> -> <display path> on stdout; points entry stores absolute path
```

## Preconditions

- Valid skill dir with SKILL.md; no prior point.

## Steps

1. Args name --point-to dir.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	dir := filepath.Join(t.TempDir(), "skill-consolidate")
	if err := writeSkillDir(dir, "---\nname: consolidate\n---\nbody\n"); err != nil {
		return err
	}
	req.ToDir = mustAbs(dir)
	req.SkillDir = req.ToDir
	req.Args = []string{req.SkillName, "--point-to", req.ToDir}
	return nil
}

```
