# Scenario

**Feature**: `--color` and `--no-color` together

```
link PATH --color --no-color -> error: cannot be specified together
```

## Preconditions

- Valid source (conflict detected before mutate).

## Steps

1. Args with both color flags.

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
	req.Args = []string{"link", req.ToDir, "--color", "--no-color"}
	return nil
}
```
