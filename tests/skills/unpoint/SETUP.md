# Scenario

**Feature**: `<name> --unpoint` removes points entry

```
skills.Run([name, --unpoint]) -> unpointed or error
```

## Preconditions

- ConfigDir isolated.

## Steps

1. Descendants seed points or not.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.SkillName = "consolidate"
	return nil
}

```
