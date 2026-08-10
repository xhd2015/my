# Scenario

**Feature**: `--status` prints gateway URLs and info for a running local gateway.

## Steps

1. Write `.my/gateway.json` with `os.Getpid()` and port `18789`; set busy port hook.
2. Run `my openclaw run --status --data-dir <fixture>`.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Status = true
	req.RunDataDir = fixtureDataDir(t, d, "with-token")
	return markGatewayRunning(t, req)
}
```