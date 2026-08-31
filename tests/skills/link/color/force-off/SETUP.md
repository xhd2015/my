# Scenario

**Feature**: `--no-color` emits no ANSI

```
link PATH --no-color -> stdout has linked without ESC
```

## Preconditions

- Source skill exists.

## Steps

1. Args link --no-color.

```go
import (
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
	req.ToDir = filepath.Join(mustAbs(dir), "SKILL.md")
	req.Args = []string{"link", req.ToDir, "--no-color"}
	return nil
}
```
