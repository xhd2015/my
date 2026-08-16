# Scenario

**Feature**: `--fzf --expand-env` shows TildeHome in fzf; still prints absolute path

```
--expand-env --fzf; select TildeHome line -> stdout abs
```

## Steps

1. Add `--expand-env`; select TildeHome (or abs-outside-home) display form.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{"--fzf", "--expand-env"}
	req.FzfSelect = displayPath(skillMD(req.SkillDir))
	return nil
}
```
