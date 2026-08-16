# Scenario

**Feature**: show first line is ShortEnvFrom skill file path under injectable DisplayEnv

```
DisplayEnv=["X=<prefix>"]
show name -> first line $X/…/SKILL.md
```

## Preconditions

- Skill under synthetic env prefix; DisplayEnv injects `X=`.

## Steps

1. Create `prefix/root/show-env/SKILL.md`.
2. DisplayEnv + Args = skill name.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	prefix := t.TempDir()
	root := filepath.Join(prefix, "root")
	body := "---\nname: show-env\n---\nShow env body\n"
	if err := makeSkillRoot(root, map[string]string{"show-env": body}); err != nil {
		return err
	}
	req.EnvPrefix = mustAbs(prefix)
	req.DisplayEnv = []string{"X=" + req.EnvPrefix}
	req.SkillRootA = mustAbs(root)
	req.SkillDir = mustAbs(filepath.Join(root, "show-env"))
	req.SkillName = "show-env"
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{Path: req.SkillRootA, AddedAt: nowRFC3339()}},
	}); err != nil {
		return err
	}
	req.Args = []string{req.SkillName}
	return nil
}
```
