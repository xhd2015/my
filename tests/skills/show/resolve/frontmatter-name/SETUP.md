# Scenario

**Feature**: exact frontmatter name: match

```
dir basename differs; frontmatter name matches query
```

## Preconditions

- Skill dir folder-x with frontmatter name: fancy-name.

## Steps

1. Args [fancy-name].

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
		"folder-x": "---\nname: fancy-name\n---\nFancy content\n",
	}); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(root)
	req.SkillDir = mustAbs(filepath.Join(root, "folder-x"))
	req.SkillName = "fancy-name"
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{Path: req.SkillRootA, AddedAt: nowRFC3339()}},
	}); err != nil {
		return err
	}
	req.Args = []string{req.SkillName}
	return nil
}

```
