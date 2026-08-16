# Scenario

**Feature**: `--fzf` interactive pick of a skill file path

```
# L2 harness
--fzf + inject TTY/LookPath/RunFZF -> no real fzf, no real tty
```

## Preconditions

- Isolated ConfigDir (root Setup).
- Parent list Setup sets `--list`; this node overrides to `--fzf`.
- Default inject: both TTY yes, fzf present. Leaves override.

## Steps

1. Seed one skill under a temp prefix (for TTY / lookpath / cancel / missing).
2. Set `--fzf` harness injectors.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{"--fzf"}
	req.FzfHarness = true
	req.StdinTTY = "yes"
	req.StdoutTTY = "yes"

	prefix := t.TempDir()
	root := filepath.Join(prefix, "root")
	if err := makeSkillRoot(root, map[string]string{
		"pick-me": "---\nname: pick-me\n---\npick body\n",
	}); err != nil {
		return err
	}
	req.EnvPrefix = mustAbs(prefix)
	req.DisplayEnv = []string{"X=" + req.EnvPrefix}
	req.SkillRootA = mustAbs(root)
	req.SkillDir = mustAbs(filepath.Join(root, "pick-me"))
	req.SkillName = "pick-me"
	return seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{Path: req.SkillRootA, AddedAt: nowRFC3339()}},
	})
}
```
