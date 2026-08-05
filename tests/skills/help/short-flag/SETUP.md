# Scenario

**Feature**: short `-h` flag

```
skills.Run([-h]) -> usage exit 0
```

## Preconditions

- Args are only -h.

## Steps

1. Set req.Args to -h.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{"-h"}
	return nil
}

```
