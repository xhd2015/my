# Scenario

**Feature**: directory without SKILL.md

```
link empty-dir -> error: skill directory missing SKILL.md
```

## Preconditions

- Empty directory (no SKILL.md).

## Steps

1. Args link empty dir.

```go
import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	dir := filepath.Join(t.TempDir(), req.SkillName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	req.SkillDir = mustAbs(dir)
	req.Args = []string{"link", req.SkillDir}
	return nil
}
```
