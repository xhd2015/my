# Scenario

**Feature**: gateway token is taken from `openclaw.json` when present.

```
Token resolver <- openclaw.json (gateway.auth.token) -> OPENCLAW_GATEWAY_TOKEN in openclaw exec
```

## Preconditions

- `openclaw.json` contains `gateway.auth.token`.

## Steps

1. Use `with-token` fixture.
2. Run command.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.RunDataDir = fixtureDataDir(t, d, "with-token")
	return nil
}
```
