# Scenario

**Feature**: default show: abs SKILL.md path, blank line, body, trailing newline

```
stdout layout per D5
```

## Preconditions

- Skill with multi-line body.

## Steps

1. Args [name] without --header.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	root := filepath.Join(t.TempDir(), "root")
	body := "---\nname: demo\n---\nLine one\nLine two\n"
	if err := makeSkillRoot(root, map[string]string{"demo": body}); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(root)
	req.SkillDir = mustAbs(filepath.Join(root, "demo"))
	req.SkillName = "demo"
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{Path: req.SkillRootA, AddedAt: nowRFC3339()}},
	}); err != nil {
		return err
	}
	req.Args = []string{req.SkillName}
	return nil
}

```
