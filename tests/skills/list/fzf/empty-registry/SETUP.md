# Scenario

**Feature**: `--fzf` on empty registry errors before TTY/fzf checks

```
empty skills.json + --fzf -> no skill dirs registered; RunFZF not called
```

## Steps

1. Clear seeded registry; keep `--fzf`.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.SkillDir = ""
	req.SkillRootA = ""
	req.DisplayEnv = nil
	return seedSkillsJSON(req.ConfigDir, &skillsFile{})
}
```
