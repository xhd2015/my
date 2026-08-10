# Scenario

**Feature**: optional `--note` is persisted with the registry entry.

```
my openclaw add data-dir <dir> --note "..." -> Config store (note field)
```

## Preconditions

- No prior registry file.
- Data directory exists.

## Steps

1. Run `my openclaw add data-dir <path> --note "dev laptop"`.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Note = "dev laptop"
	return nil
}
```