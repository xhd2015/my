# Scenario

**Feature**: multi-root discovery lists skills from all roots

```
two roots with skills -> list shows both basenames SOURCE=dir
```

## Preconditions

- Two skill roots each with one child skill.

## Steps

1. Create roots alpha/skill-a and beta/skill-b; seed both; --list.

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
	return seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{
			{Path: req.SkillRootA, AddedAt: nowRFC3339()},
			{Path: req.SkillRootB, AddedAt: nowRFC3339()},
		},
	})
}

```
