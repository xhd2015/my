# Scenario

**Feature**: `link` cannot combine with `--list`

```
Args [link, path, --list] -> error
```

## Preconditions

- Conflicting root action.

## Steps

1. Set Args.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	dir := filepath.Join(t.TempDir(), "skill")
	if err := writeSkillDir(dir, "# s\n"); err != nil {
		return err
	}
	req.Args = []string{"link", filepath.Join(mustAbs(dir), "SKILL.md"), "--list"}
	return nil
}
```
