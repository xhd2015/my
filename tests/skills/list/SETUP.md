# Scenario

**Feature**: `--list` discovers skills from roots and points

```
skills.Run([--list]) -> NAME/SOURCE/PATH table or empty error
```

## Preconditions

- ConfigDir isolated.

## Steps

1. Set Args to --list; descendants seed roots/points.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{"--list"}
	return nil
}

```
