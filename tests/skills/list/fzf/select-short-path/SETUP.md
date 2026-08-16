# Scenario

**Feature**: `--fzf` selection of a shortened line prints the absolute path

```
DisplayEnv X=<prefix>; select $X/…/SKILL.md -> stdout abs …/SKILL.md
fzf lines omit "N skills"
```

## Steps

1. Inherit fixture; set FzfSelect to ShortEnvFrom form.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.FzfSelect = displayPathFrom(skillMD(req.SkillDir), req.DisplayEnv)
	return nil
}
```
