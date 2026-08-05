# Scenario

**Feature**: populated registry shows paths and notes

```
skills.json with one skill_dir -> table includes path and note
```

## Preconditions

- One registered skill root with note.

## Steps

1. Create skill root dir; seed skills.json; list-dirs.

```go
import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	root := filepath.Join(t.TempDir(), "skills-root")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(root)
	req.Note = "team skills"
	return seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{
			Path:    req.SkillRootA,
			Note:    req.Note,
			AddedAt: nowRFC3339(),
		}},
	})
}

```
