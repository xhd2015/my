# Scenario

**Feature**: re-adding already registered path

```
same abs path already in skill_dirs -> warning, exit 0
```

## Preconditions

- Path already registered.

## Steps

1. Seed registry with path; create dir; re-add.

```go
import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	dir := filepath.Join(t.TempDir(), "dup-root")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(dir)
	return seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{{
			Path:    req.SkillRootA,
			Note:    "original",
			AddedAt: nowRFC3339(),
		}},
	})
}

```
