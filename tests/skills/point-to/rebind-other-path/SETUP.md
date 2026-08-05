# Scenario

**Feature**: rebind point to a different skill dir

```
existing point A; --point-to B -> points to B
```

## Preconditions

- Two valid skill dirs; point currently A.

## Steps

1. Seed A; point-to B.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	base := t.TempDir()
	a := filepath.Join(base, "skill-a")
	b := filepath.Join(base, "skill-b")
	if err := writeSkillDir(a, "# a\n"); err != nil {
		return err
	}
	if err := writeSkillDir(b, "# b\n"); err != nil {
		return err
	}
	req.OtherDir = mustAbs(a)
	req.ToDir = mustAbs(b)
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		Points: map[string]pointEntry{
			req.SkillName: {Path: req.OtherDir, AddedAt: nowRFC3339()},
		},
	}); err != nil {
		return err
	}
	req.Args = []string{req.SkillName, "--point-to", req.ToDir}
	return nil
}

```
