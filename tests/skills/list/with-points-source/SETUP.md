# Scenario

**Feature**: point to the same skill dir as a discovered skill is listed once

```
registry with root skill + point to that same dir -> one …/SKILL.md line
```

## Preconditions

- One root with skill; one points entry.

## Steps

1. Seed skill_dirs and points; --list.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	root := filepath.Join(t.TempDir(), "root")
	if err := makeSkillRoot(root, map[string]string{
		"from-dir": "# dir skill\n",
	}); err != nil {
		return err
	}
	// pointed skill also under same root for simplicity
	req.SkillRootA = mustAbs(root)
	req.SkillDir = mustAbs(filepath.Join(root, "from-dir"))
	req.SkillName = "alias-name"
	return seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{Path: req.SkillRootA, AddedAt: nowRFC3339()}},
		Points: map[string]pointEntry{
			req.SkillName: {Path: req.SkillDir, AddedAt: nowRFC3339()},
		},
	})
}

```
