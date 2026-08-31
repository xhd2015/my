# Scenario

**Feature**: destination exists as regular file → hard error

```
dest SKILL.md is regular file -> error: destination exists and is not a symlink
```

## Preconditions

- Agents dest path is a regular file.

## Steps

1. Write regular file at dest; Args link.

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
	if err := os.WriteFile(filepath.Join(destDir, "SKILL.md"), []byte("copied\n"), 0o644); err != nil {
		return err
	}
	req.Args = []string{"link", req.ToDir}
	return nil
}
```
