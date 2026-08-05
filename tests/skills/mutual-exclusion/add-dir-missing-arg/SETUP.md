# Scenario

**Feature**: `--add-dir` without DIR argument

```
Args [--add-dir] alone -> error
```

## Preconditions

- Missing required value.

## Steps

1. Set Args.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{"--add-dir"}
	return nil
}

```
