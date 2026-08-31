# Scenario

**Feature**: re-link same target prints already linked

```
existing symlink same target -> already linked: DEST -> SRC; exit 0
```

## Preconditions

- Correct symlink already installed under HomeDir.

## Steps

1. Create source + dest symlink; Args link src.

```go
import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	dir := filepath.Join(t.TempDir(), "src", req.SkillName)
	if err := writeSkillDir(dir, "# s\n"); err != nil {
		return err
	}
	req.SkillDir = mustAbs(dir)
	req.ToDir = filepath.Join(req.SkillDir, "SKILL.md")
	destDir := filepath.Join(req.HomeDir, ".agents", "skills", req.SkillName)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	dest := filepath.Join(destDir, "SKILL.md")
	if err := os.Symlink(req.ToDir, dest); err != nil {
		return err
	}
	req.SnapshotOf = destDir
	req.PreListing = listRelPaths(destDir)
	req.Args = []string{"link", req.ToDir}
	return nil
}
```
