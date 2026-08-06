# Scenario

**Feature**: `--list` (and bare no-args) discovers skills from roots and points

```
skills.Run([--list]) or skills.Run([]) -> NAME/SOURCE/PATH table or empty error
```

## Preconditions

- ConfigDir isolated.

## Steps

1. Set Args to --list by default; bare-* leaves override to `[]`; descendants seed roots/points.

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
