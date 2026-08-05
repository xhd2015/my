# Scenario

**Feature**: duplicate with --note updates note

```
re-add with --note updated -> note stored as updated, warning exit 0
```

## Preconditions

- Already registered with note original.

## Steps

1. --add-dir same --note updated.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Note = "updated"
	req.Args = []string{"--add-dir", req.SkillRootA, "--note", req.Note}
	return nil
}

```
