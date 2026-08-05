# Scenario

**Feature**: `--remove-dir <DIR>` unregisters a skill root

```
skills.Run([--remove-dir, DIR]) -> remove entry or error
```

## Preconditions

- ConfigDir isolated.

## Steps

1. Descendants seed or omit registration.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.SkillName = "remove-dir"
	return nil
}

```
