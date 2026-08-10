# Scenario

**Feature**: detached `--restart` writes `.my/gateway.json` with the selected gateway port.

## Steps

1. Use token fixture data dir (gateway not running).
2. Run `my openclaw run --restart --data-dir <fixture>`.
3. Assert bookkeeping file created with gateway port.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Restart = true
	req.RunDataDir = fixtureDataDir(t, d, "with-token")
	req.BusyPorts = "18789"
	return nil
}
```