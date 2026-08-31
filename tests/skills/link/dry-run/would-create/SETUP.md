# Scenario

**Feature**: dry-run would mkdir + ln -s when dest absent

```
[dry-run] would mkdir …; [dry-run] would ln -s SRC DEST; no FS write
```

## Preconditions

- Source exists; agents skill dir absent.

## Steps

1. Snapshot empty agents root path parent; Args link --dry-run.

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
	agents := filepath.Join(req.HomeDir, ".agents", "skills")
	if err := os.MkdirAll(agents, 0o755); err != nil {
		return err
	}
	req.SnapshotOf = agents
	req.PreListing = listRelPaths(agents)
	req.Args = []string{"link", req.ToDir, "--dry-run"}
	return nil
}
```
