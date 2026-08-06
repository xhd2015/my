# Scenario

**Feature**: bare `my skills` (no args) lists like `--list`

```
two roots with skills -> skills.Run([]) same table as --list
```

## Preconditions

- Two skill roots each with one child skill.
- Parent list Setup sets Args to `--list`; this leaf overrides to empty args.

## Steps

1. Create roots alpha/skill-a and beta/skill-b; seed both; Args = [].

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	base := t.TempDir()
	a := filepath.Join(base, "root-a")
	b := filepath.Join(base, "root-b")
	if err := makeSkillRoot(a, map[string]string{
		"skill-a": "---\nname: skill-a\n---\nbody-a\n",
	}); err != nil {
		return err
	}
	if err := makeSkillRoot(b, map[string]string{
		"skill-b": "---\nname: skill-b\n---\nbody-b\n",
	}); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(a)
	req.SkillRootB = mustAbs(b)
	req.Args = []string{} // bare: override parent --list
	return seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{
			{Path: req.SkillRootA, AddedAt: nowRFC3339()},
			{Path: req.SkillRootB, AddedAt: nowRFC3339()},
		},
	})
}

```
