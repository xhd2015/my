# Scenario

**Feature**: show with `--expand-env` first line is TildeHome of SKILL.md (no `$X`)

```
DisplayEnv=["X=<prefix>"] + Args [--expand-env, name]
first line = TildeHome(…/SKILL.md)
```

## Preconditions

- Same env-prefix fixture; `--expand-env` valid with skill name.

## Steps

1. Create skill under prefix; inject DisplayEnv.
2. Args = `--expand-env`, skill name.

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
	body := "---\nname: show-expand\n---\nExpand show body\n"
	if err := makeSkillRoot(root, map[string]string{"show-expand": body}); err != nil {
		return err
	}
	req.EnvPrefix = mustAbs(prefix)
	req.DisplayEnv = []string{"X=" + req.EnvPrefix}
	req.SkillRootA = mustAbs(root)
	req.SkillDir = mustAbs(filepath.Join(root, "show-expand"))
	req.SkillName = "show-expand"
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{Path: req.SkillRootA, AddedAt: nowRFC3339()}},
	}); err != nil {
		return err
	}
	req.Args = []string{"--expand-env", req.SkillName}
	return nil
}
```
