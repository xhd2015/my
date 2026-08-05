# Scenario

**Feature**: TO-DIR exists but lacks SKILL.md

```
dir without SKILL.md -> error exit 1
```

## Preconditions

- Empty directory.

## Steps

1. --point-to empty dir.

```go
import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	dir := filepath.Join(t.TempDir(), "no-skill-md")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	req.ToDir = mustAbs(dir)
	req.Args = []string{req.SkillName, "--point-to", req.ToDir}
	return nil
}

```
