# Scenario

**Feature**: list PATH column shows `TildeHome` of skill **file** under user home

```
skill root under $HOME -> --list PATH shows ~/…/home-skill/SKILL.md
skills.json still stores absolute root path
```

## Preconditions

- Skill root and skill directory live **under real user home** (not only `t.TempDir()`, which is often outside home so TildeHome is identity).
- ConfigDir stays isolated under `t.TempDir()` (parent SETUP).
- No process env mutation / chdir.
- DisplayEnv left nil (production ShortEnv); under-home fixtures without matching env aliases fall back to tilde form.

## Steps

1. Create a unique skill root under `$HOME/.cache/my-skills-doctest-…` with one child skill.
2. Seed `skills.json` with the absolute root path.
3. Run `--list` (default from parent).

```go
import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	if home == "" {
		t.Fatal("UserHomeDir empty")
	}
	cacheBase := filepath.Join(home, ".cache", "my-skills-doctest")
	if err := os.MkdirAll(cacheBase, 0o755); err != nil {
		return err
	}
	root, err := os.MkdirTemp(cacheBase, "list-tilde-home-")
	if err != nil {
		return err
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })

	if err := makeSkillRoot(root, map[string]string{
		"home-skill": "---\nname: home-skill\n---\nUnder home body\n",
	}); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(root)
	req.SkillDir = mustAbs(filepath.Join(root, "home-skill"))
	req.SkillName = "home-skill"
	return seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{Path: req.SkillRootA, AddedAt: nowRFC3339()}},
	})
}
```
