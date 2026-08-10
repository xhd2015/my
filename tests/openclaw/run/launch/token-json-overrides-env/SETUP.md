# Scenario

**Feature**: json token takes precedence over `.env` when both are present.

```
Token resolver <- openclaw.json (preferred) over .env -> json token in openclaw exec
```

## Preconditions

- Both `openclaw.json` token and `.env` token exist with different values.

## Steps

1. Use `with-both` fixture.
2. Run command.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.RunDataDir = fixtureDataDir(t, d, "with-both")
	return nil
}
```
