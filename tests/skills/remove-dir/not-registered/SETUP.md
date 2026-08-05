# Scenario

**Feature**: remove path not in registry

```
not registered -> error: skill dir not registered, exit 1
```

## Preconditions

- Path exists on disk but not in skills.json.

## Steps

1. Create dir; empty registry; --remove-dir.

```go
import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	dir := filepath.Join(t.TempDir(), "untracked")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(dir)
	req.Args = []string{"--remove-dir", req.SkillRootA}
	return nil
}

```
