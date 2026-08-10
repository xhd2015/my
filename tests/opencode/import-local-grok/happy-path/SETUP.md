# Scenario

**Feature**: first import into empty OpenCode auth store.

## Steps

1. Leaf tests set `MY_GROK_AUTH_PATH` to grok fixtures.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.PreseedAuthJSON = nil
	return nil
}
```