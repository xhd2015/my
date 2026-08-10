# Scenario

**Feature**: `--restart` starts gateway when it is not running (requires `--data-dir`).

## Steps

1. Ensure gateway is not running.
2. Run `my openclaw run --restart --data-dir <fixture>`.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Restart = true
	req.RunDataDir = fixtureDataDir(t, d, "with-token")
	return nil
}
```