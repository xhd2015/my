# Scenario

**Feature**: exact points key wins over discovery

```
points[dup] -> specific path even if basename dup exists elsewhere
```

## Preconditions

- Two roots with dup; points[my-dup] to one of them; query my-dup.

## Steps

1. Seed points; Args [my-dup].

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
	if err := makeSkillRoot(a, map[string]string{"dup": "# from-a WINNER\n"}); err != nil {
		return err
	}
	if err := makeSkillRoot(b, map[string]string{"dup": "# from-b\n"}); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(a)
	req.SkillRootB = mustAbs(b)
	req.SkillDir = mustAbs(filepath.Join(a, "dup"))
	req.SkillName = "my-dup"
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{
			{Path: req.SkillRootA, AddedAt: nowRFC3339()},
			{Path: req.SkillRootB, AddedAt: nowRFC3339()},
		},
		Points: map[string]pointEntry{
			req.SkillName: {Path: req.SkillDir, AddedAt: nowRFC3339()},
		},
	}); err != nil {
		return err
	}
	req.Args = []string{req.SkillName}
	return nil
}

```
