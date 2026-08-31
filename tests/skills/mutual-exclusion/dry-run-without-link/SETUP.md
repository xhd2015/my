# Scenario

**Feature**: `--dry-run` only valid with `link`

```
Args [--dry-run] or [--list, --dry-run] -> error: --dry-run is only valid with link
```

## Preconditions

- No link subcommand.

## Steps

1. Args --list --dry-run.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{"--list", "--dry-run"}
	return nil
}
```
