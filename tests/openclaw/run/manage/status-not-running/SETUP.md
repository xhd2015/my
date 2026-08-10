# Scenario

**Feature**: `--status` errors when the local gateway is not running.

## Steps

1. Ensure gateway is not running (default stub state).
2. Run `my openclaw run --status`.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Status = true
	return nil
}
```