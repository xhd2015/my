# Scenario

**Feature**: add-dir rejects invalid paths

```
missing or non-dir -> error: on stderr, exit 1
```

## Preconditions

- Path either missing or is a file.

## Steps

1. Descendants craft invalid targets.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.SkillName = "invalid-path"
	return nil
}

```
