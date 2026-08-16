# Scenario

**Feature**: `--list --expand-env` uses TildeHome for PATH (no `$VAR`)

```
DisplayEnv=["X=<prefix>"] + Args [--list --expand-env]
PATH = TildeHome(…/SKILL.md)  # not $X/…
```

## Preconditions

- Same synthetic prefix fixture as env-short; `--expand-env` overrides env shortening.

## Steps

1. Create skill under prefix; inject `X=<prefix>` DisplayEnv.
2. Args = `--list --expand-env`.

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
	if err := makeSkillRoot(root, map[string]string{
		"expand-skill": "---\nname: expand-skill\n---\nexpand body\n",
	}); err != nil {
		return err
	}
	req.EnvPrefix = mustAbs(prefix)
	req.DisplayEnv = []string{"X=" + req.EnvPrefix}
	req.SkillRootA = mustAbs(root)
	req.SkillDir = mustAbs(filepath.Join(root, "expand-skill"))
	req.SkillName = "expand-skill"
	req.Args = []string{"--list", "--expand-env"}
	return seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{Path: req.SkillRootA, AddedAt: nowRFC3339()}},
	})
}
```
