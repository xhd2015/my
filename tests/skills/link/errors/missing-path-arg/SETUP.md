# Scenario

**Feature**: `link` without path argument

```
Args [link] -> error: link requires a path argument
```

## Preconditions

- None beyond HomeDir.

## Steps

1. Args link only.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{"link"}
	return nil
}
```
