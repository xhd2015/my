# Scenario

**Feature**: same basename in two roots is ambiguous without point

```
root-a/dup and root-b/dup -> ambiguous for name dup
```

## Preconditions

- Two roots each with child dup.

## Steps

1. Args [dup].

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	base := t.TempDir()
	a := filepath.Join(base, "ra")
	b := filepath.Join(base, "rb")
	if err := makeSkillRoot(a, map[string]string{"dup": "# a\n"}); err != nil {
		return err
	}
	if err := makeSkillRoot(b, map[string]string{"dup": "# b\n"}); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(a)
	req.SkillRootB = mustAbs(b)
	req.SkillName = "dup"
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{
			{Path: req.SkillRootA, AddedAt: nowRFC3339()},
			{Path: req.SkillRootB, AddedAt: nowRFC3339()},
		},
	}); err != nil {
		return err
	}
	req.Args = []string{req.SkillName}
	return nil
}

```
