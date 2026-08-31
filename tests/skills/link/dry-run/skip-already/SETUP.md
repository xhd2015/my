# Scenario

**Feature**: dry-run skip when already linked

```
[dry-run] skip: already linked DEST -> SRC; FS unchanged
```

## Preconditions

- Correct symlink already present.

## Steps

1. Pre-create symlink; Args link --dry-run.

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
	if err := os.Symlink(req.ToDir, filepath.Join(destDir, "SKILL.md")); err != nil {
		return err
	}
	req.SnapshotOf = destDir
	req.PreListing = listRelPaths(destDir)
	req.Args = []string{"link", "--dry-run", req.ToDir}
	return nil
}
```
