# Scenario

**Feature**: second install is a no-op when the marked region is already canonical

```
Skills library first run installs -> SecondArgs same -> already installed; Bash rc bytes unchanged
```

## Steps

1. Keep empty `.bash_profile` from parent (no markers).
2. Set `SecondArgs` to the same installer flags.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.SecondArgs = []string{"--fzf", "--bash-integration"}
	return nil
}
```
