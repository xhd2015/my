# Scenario

**Feature**: `--header` without frontmatter: path + blank; warning

```
skill body without --- fence -> warning: no YAML frontmatter exit 0
```

## Preconditions

- Skill with plain markdown body.

## Steps

1. Args name --header.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	root := filepath.Join(t.TempDir(), "root")
	if err := makeSkillRoot(root, map[string]string{"plain": "# just body\nno frontmatter\n"}); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(root)
	req.SkillDir = mustAbs(filepath.Join(root, "plain"))
	req.SkillName = "plain"
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{Path: req.SkillRootA, AddedAt: nowRFC3339()}},
	}); err != nil {
		return err
	}
	req.Args = []string{req.SkillName, "--header"}
	return nil
}

```
