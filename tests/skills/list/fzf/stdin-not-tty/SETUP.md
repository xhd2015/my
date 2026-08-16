# Scenario

**Feature**: `--fzf` errors when stdin is not a terminal

```
stdin TTY=no, stdout TTY=yes -> error, no RunFZF
```

## Steps

1. Inherit fixture; mark stdin not a tty.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.StdinTTY = "no"
	return nil
}
```
