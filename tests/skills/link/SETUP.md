# Scenario

**Feature**: `my skills link` symlinks a skill into `~/.agents/skills/<name>/SKILL.md`

```
skills.Run([link, path, …], Options{HomeDir}) -> symlink under $HomeDir/.agents/skills
```

## Preconditions

- Isolated `HomeDir` under `t.TempDir()` (never real `~/.agents`).
- Source skill dir with `SKILL.md` unless error leaf.
- Link does not mutate `skills.json`.

## Steps

1. Set `HomeDir`; descendants build source path and Args.

```go
import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	home := filepath.Join(t.TempDir(), "home")
	if err := os.MkdirAll(home, 0o755); err != nil {
		return err
	}
	req.HomeDir = home
	req.SkillName = "choose-correct-go-version"
	return nil
}
```
