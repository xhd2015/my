# Scenario

**Feature**: stale point path missing or invalid SKILL.md

```
points[name] path gone -> error: pointed skill missing or invalid
```

## Preconditions

- points entry with non-existent path.

## Steps

1. Seed stale point; Args [name].

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.SkillDir = mustAbs(filepath.Join(t.TempDir(), "gone-skill"))
	req.SkillName = "stale"
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		Points: map[string]pointEntry{
			req.SkillName: {Path: req.SkillDir, AddedAt: nowRFC3339()},
		},
	}); err != nil {
		return err
	}
	req.Args = []string{req.SkillName}
	return nil
}

```
