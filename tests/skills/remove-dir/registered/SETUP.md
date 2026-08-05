# Scenario

**Feature**: remove registered dir

```
registered path -> removed skill dir: <abs>, entry gone
```

## Preconditions

- Path in skill_dirs.

## Steps

1. Seed entry; --remove-dir abs.

```go
import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	dir := filepath.Join(t.TempDir(), "to-remove")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(dir)
	if err := seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{Path: req.SkillRootA, AddedAt: nowRFC3339()}},
	}); err != nil {
		return err
	}
	req.Args = []string{"--remove-dir", req.SkillRootA}
	return nil
}

```
