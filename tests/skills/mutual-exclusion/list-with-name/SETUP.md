# Scenario

**Feature**: `--list` with skill name is invalid

```
Args [--list, some-name] -> error
```

## Preconditions

- Conflicting root flag and name.

## Steps

1. Set Args.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{"--list", "some-name"}
	return nil
}

```
