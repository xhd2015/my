# Scenario

**Feature**: duplicate without note change still warns exit 0

```
re-add same path -> warning: skill dir already registered
```

## Preconditions

- Already registered.

## Steps

1. --add-dir same path, no --note.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{"--add-dir", req.SkillRootA}
	return nil
}

```
