# Scenario

**Feature**: `--list-dirs` prints registered skill roots

```
skills.Run([--list-dirs]) -> PATH/NOTE/ADDED_AT table or empty soft message
```

## Preconditions

- ConfigDir isolated.

## Steps

1. Set Args to --list-dirs; descendants seed registry state.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{"--list-dirs"}
	return nil
}

```
