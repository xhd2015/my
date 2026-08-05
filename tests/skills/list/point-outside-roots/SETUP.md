# Scenario

**Feature**: skill outside any skill_dir listed only via point

```
points to skill not under registered roots; no skill_dirs empty? need either roots or points
```

## Preconditions

- No skill_dirs (or empty); only points entry to external skill.

## Steps

1. Create external skill dir; seed only points; --list.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	ext := filepath.Join(t.TempDir(), "external-skill")
	if err := writeSkillDir(ext, "# external\n"); err != nil {
		return err
	}
	req.SkillDir = mustAbs(ext)
	req.SkillName = "external"
	// skill_dirs empty; only points — list should still work with points present
	return seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{},
		Points: map[string]pointEntry{
			req.SkillName: {Path: req.SkillDir, AddedAt: nowRFC3339()},
		},
	})
}

```
