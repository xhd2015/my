# Scenario

**Feature**: destination symlink points elsewhere → hard error

```
existing symlink to other path -> error: destination already linked elsewhere
```

## Preconditions

- Dest symlink to a different SKILL.md.

## Steps

1. Create other target symlink; Args link desired source.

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
	if err := writeSkillDir(dir, "# want\n"); err != nil {
		return err
	}
	other := filepath.Join(t.TempDir(), "other", "other-skill")
	if err := writeSkillDir(other, "# other\n"); err != nil {
		return err
	}
	req.SkillDir = mustAbs(dir)
	req.ToDir = filepath.Join(req.SkillDir, "SKILL.md")
	req.OtherDir = filepath.Join(mustAbs(other), "SKILL.md")
	destDir := filepath.Join(req.HomeDir, ".agents", "skills", req.SkillName)
	if err := os.MkdirAll(destDir, 0o755); err != nil {
		return err
	}
	if err := os.Symlink(req.OtherDir, filepath.Join(destDir, "SKILL.md")); err != nil {
		return err
	}
	req.Args = []string{"link", req.ToDir}
	return nil
}
```
