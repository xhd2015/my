# Scenario

**Feature**: import surfaces errors for invalid or missing grok auth inputs.

## Context

- Each leaf sets `MY_GROK_AUTH_PATH` to a fixture or missing path.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.SecondGrokPath = ""
	return nil
}
```