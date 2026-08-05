# Scenario

**Feature**: root flags mutually exclusive; invalid flag combinations error

```
conflicting Args -> error exit non-zero
```

## Preconditions

- ConfigDir isolated; no special fixtures.

## Steps

1. Descendants set conflicting Args.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Note = "mutex"
	return nil
}

```
