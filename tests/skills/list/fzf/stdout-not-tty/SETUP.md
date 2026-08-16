# Scenario

**Feature**: `--fzf` proceeds when stdout is not a terminal

```
stdin TTY=yes, stdout TTY=no, FzfSelect set -> Skills library RunFZF -> abs path on stdout
```

## Steps

1. Inherit fixture; mark stdout not a tty; select the env-short skill line.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.StdoutTTY = "no"
	req.FzfSelect = displayPathFrom(skillMD(req.SkillDir), req.DisplayEnv)
	return nil
}
```
