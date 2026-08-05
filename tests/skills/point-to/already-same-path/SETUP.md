# Scenario

**Feature**: already pointed to same path → warning exit 0

```
points already name->path; re-point same -> warning: already pointed
```

## Preconditions

- Existing identical point.

## Steps

1. Seed point; re-run same --point-to.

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
	req.ToDir = mustAbs(dir)
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		Points: map[string]pointEntry{
			req.SkillName: {Path: req.ToDir, AddedAt: nowRFC3339()},
		},
	}); err != nil {
		return err
	}
	req.Args = []string{req.SkillName, "--point-to", req.ToDir}
	return nil
}

```
