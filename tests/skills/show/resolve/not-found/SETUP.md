# Scenario

**Feature**: zero matches → not found error

```
query no-such-skill -> error exit 1
```

## Preconditions

- Root with unrelated skill.

## Steps

1. Args [no-such-skill].

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	root := filepath.Join(t.TempDir(), "root")
	if err := makeSkillRoot(root, map[string]string{"only-one": "# x\n"}); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(root)
	req.SkillName = "no-such-skill"
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{Path: req.SkillRootA, AddedAt: nowRFC3339()}},
	}); err != nil {
		return err
	}
	req.Args = []string{req.SkillName}
	return nil
}

```
