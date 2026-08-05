# Scenario

**Feature**: add-dir succeeds for existing directory

```
existing dir -> entry with abs path and added_at
```

## Preconditions

- Target directory exists.

## Steps

1. Create empty skill root directory for registration.

```go
import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	dir := filepath.Join(t.TempDir(), "new-skill-root")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(dir)
	return nil
}

```
