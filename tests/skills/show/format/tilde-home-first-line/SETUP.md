# Scenario

**Feature**: show first line is `pathfmt.TildeHome(SKILL.md)` when skill is under home

```
skill under $HOME -> show first line ~/…/SKILL.md (not absolute home prefix)
```

## Preconditions

- Skill directory under real user home (meaningful TildeHome shortening).
- ConfigDir isolated under `t.TempDir()`.

## Steps

1. Create skill root + skill under `$HOME/.cache/my-skills-doctest-…`.
2. Seed registry; Args = skill name.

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
	root, err := os.MkdirTemp(cacheBase, "show-tilde-home-")
	if err != nil {
		return err
	}
	t.Cleanup(func() { _ = os.RemoveAll(root) })

	body := "---\nname: home-show\n---\nHOME_SHOW_BODY\n"
	if err := makeSkillRoot(root, map[string]string{"home-show": body}); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(root)
	req.SkillDir = mustAbs(filepath.Join(root, "home-show"))
	req.SkillName = "home-show"
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{Path: req.SkillRootA, AddedAt: nowRFC3339()}},
	}); err != nil {
		return err
	}
	req.Args = []string{req.SkillName}
	return nil
}
```
