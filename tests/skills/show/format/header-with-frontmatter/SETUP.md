# Scenario

**Feature**: `--header` prints path + blank + YAML frontmatter only

```
Args [name, --header] with frontmatter skill
```

## Preconditions

- Skill with YAML frontmatter.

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
	body := "---\nname: hdr\ndescription: d\n---\nBODY_SHOULD_NOT_APPEAR\n"
	if err := makeSkillRoot(root, map[string]string{"hdr": body}); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(root)
	req.SkillDir = mustAbs(filepath.Join(root, "hdr"))
	req.SkillName = "hdr"
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{Path: req.SkillRootA, AddedAt: nowRFC3339()}},
	}); err != nil {
		return err
	}
	req.Args = []string{req.SkillName, "--header"}
	return nil
}

```
