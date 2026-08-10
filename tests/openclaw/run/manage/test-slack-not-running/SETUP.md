# Scenario

**Feature**: `--test-slack` errors when the local gateway is not running.

## Steps

1. Ensure gateway is not running.
2. Run `my openclaw run --test-slack`.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.TestSlack = true
	return nil
}
```