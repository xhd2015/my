# Scenario

**Feature**: `--stop` warns when the local gateway is not running.

## Steps

1. Seed data dir with `openclaw.json` fixture (no bookkeeping).
2. Run `my openclaw run --stop --data-dir <fixture>`.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Stop = true
	req.RunDataDir = fixtureDataDir(t, d, "with-token")
	return nil
}
```