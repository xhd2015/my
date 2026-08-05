# Scenario

**Feature**: `--remove-dir` without DIR

```
Args [--remove-dir] -> error
```

## Preconditions

- Missing value.

## Steps

1. Set Args.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{"--remove-dir"}
	return nil
}

```
