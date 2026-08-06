# Scenario

**Feature**: import creates `xai` oauth entry and secure file mode.

## Steps

1. Use valid grok fixture from `testdata/grok-auth-valid.json`.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	req.GrokAuthPath = copyFixture(t, d, "testdata/grok-auth-valid.json")
	return nil
}
```