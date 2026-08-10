# Scenario

**Feature**: gateway token falls back to `.env` when json has no token.

```
Token resolver <- .env (OPENCLAW_GATEWAY_TOKEN) -> podman run env
```

## Preconditions

- `openclaw.json` lacks `gateway.auth.token`.
- `.env` contains `OPENCLAW_GATEWAY_TOKEN=env-gateway-token`.

## Steps

1. Use `with-env-only` fixture.
2. Run command.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.RunDataDir = fixtureDataDir(t, d, "with-env-only")
	req.PodmanImageExists = true
	return nil
}
```