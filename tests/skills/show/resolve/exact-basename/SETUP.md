# Scenario

**Feature**: exact directory basename match

```
name=hello-skill matches child hello-skill/
```

## Preconditions

- Root with skill hello-skill.

## Steps

1. Seed root; Args [hello-skill].

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	root := filepath.Join(t.TempDir(), "root")
	body := "---\nname: hello-skill\n---\nHello body\n"
	if err := makeSkillRoot(root, map[string]string{"hello-skill": body}); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(root)
	req.SkillDir = mustAbs(filepath.Join(root, "hello-skill"))
	req.SkillName = "hello-skill"
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{Path: req.SkillRootA, AddedAt: nowRFC3339()}},
	}); err != nil {
		return err
	}
	req.Args = []string{req.SkillName}
	return nil
}

```
