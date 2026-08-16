# Scenario

**Feature**: `--fzf` errors when stdout is not a terminal

```
stdin TTY=yes, stdout TTY=no -> error, no RunFZF
```

## Steps

1. Inherit fixture; mark stdout not a tty.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.StdoutTTY = "no"
	return nil
}
```
