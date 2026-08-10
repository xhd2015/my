# Scenario

**Feature**: `--restart` stops a running gateway and starts it again detached.

## Steps

1. Write `.my/gateway.json` with `os.Getpid()` and port `18789`; set busy port hook.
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
	return markGatewayRunning(t, req)
}
```