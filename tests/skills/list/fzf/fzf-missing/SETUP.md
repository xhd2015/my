# Scenario

**Feature**: `--fzf` errors when fzf is not on PATH

```
LookPath(fzf) fail -> error: fzf not found
```

## Steps

1. Inherit TTY-yes fixture; force LookPath miss.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.FzfMissing = true
	return nil
}
```
