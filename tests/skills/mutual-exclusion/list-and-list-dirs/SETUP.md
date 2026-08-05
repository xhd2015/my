# Scenario

**Feature**: `--list` and `--list-dirs` together invalid

```
Args [--list, --list-dirs] -> error
```

## Preconditions

- Two root flags.

## Steps

1. Set Args.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{"--list", "--list-dirs"}
	return nil
}

```
