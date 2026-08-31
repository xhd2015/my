# Scenario

**Feature**: skill directory arg links its SKILL.md

```
link <skill-dir> -> same dest layout as file arg
```

## Preconditions

- Valid skill directory.

## Steps

1. Args: link <abs skill dir>.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	dir := filepath.Join(t.TempDir(), "src", req.SkillName)
	if err := writeSkillDir(dir, "# body\n"); err != nil {
		return err
	}
	req.SkillDir = mustAbs(dir)
	req.ToDir = filepath.Join(req.SkillDir, "SKILL.md")
	req.Args = []string{"link", req.SkillDir}
	return nil
}
```
