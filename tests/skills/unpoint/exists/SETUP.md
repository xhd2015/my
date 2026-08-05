# Scenario

**Feature**: unpoint existing name

```
points has name -> unpointed <name>, entry removed
```

## Preconditions

- points[consolidate] present.

## Steps

1. Seed point; Args name --unpoint.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	dir := filepath.Join(t.TempDir(), "s")
	if err := writeSkillDir(dir, "# x\n"); err != nil {
		return err
	}
	req.SkillDir = mustAbs(dir)
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		Points: map[string]pointEntry{
			req.SkillName: {Path: req.SkillDir, AddedAt: nowRFC3339()},
		},
	}); err != nil {
		return err
	}
	req.Args = []string{req.SkillName, "--unpoint"}
	return nil
}

```
