# Scenario

**Feature**: prefix matches two basenames → ambiguous

```
query co matches cool-a and cool-b -> error lists candidates
```

## Preconditions

- Two skills cool-a and cool-b.

## Steps

1. Args [co].

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	root := filepath.Join(t.TempDir(), "root")
	if err := makeSkillRoot(root, map[string]string{
		"cool-a": "# a\n",
		"cool-b": "# b\n",
	}); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(root)
	req.SkillName = "co"
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{Path: req.SkillRootA, AddedAt: nowRFC3339()}},
	}); err != nil {
		return err
	}
	req.Args = []string{req.SkillName}
	return nil
}

```
