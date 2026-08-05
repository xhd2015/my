# Scenario

**Feature**: unique basename prefix resolves

```
query consolidate matches only consolidate-skill-doc
```

## Preconditions

- Root with consolidate-skill-doc only matching prefix.

## Steps

1. Args [consolidate].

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
		"consolidate-skill-doc": "---\nname: consolidate-skill-doc\n---\nConsolidate me\n",
		"other-skill":           "# other\n",
	}); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(root)
	req.SkillDir = mustAbs(filepath.Join(root, "consolidate-skill-doc"))
	req.SkillName = "consolidate"
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{Path: req.SkillRootA, AddedAt: nowRFC3339()}},
	}); err != nil {
		return err
	}
	req.Args = []string{req.SkillName}
	return nil
}

```
