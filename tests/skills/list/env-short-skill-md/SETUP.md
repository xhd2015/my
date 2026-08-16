# Scenario

**Feature**: list PATH uses ShortEnvFrom with injectable DisplayEnv → `$X/…/SKILL.md`

```
DisplayEnv=["X=<prefix>"]
skill under prefix -> --list PATH = $X/…/name/SKILL.md
```

## Preconditions

- Synthetic absolute prefix via `t.TempDir()`; no process env mutation.
- `req.DisplayEnv` non-nil so product uses `ShortEnvFrom` (not live os.Environ).

## Steps

1. Create `prefix/root/env-skill/SKILL.md`.
2. Set `DisplayEnv=["X=<prefix>"]`, seed skill root, run `--list`.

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
		"env-skill": "---\nname: env-skill\n---\nenv-short body\n",
	}); err != nil {
		return err
	}
	req.EnvPrefix = mustAbs(prefix)
	req.DisplayEnv = []string{"X=" + req.EnvPrefix}
	req.SkillRootA = mustAbs(root)
	req.SkillDir = mustAbs(filepath.Join(root, "env-skill"))
	req.SkillName = "env-skill"
	return seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{Path: req.SkillRootA, AddedAt: nowRFC3339()}},
	})
}
```
