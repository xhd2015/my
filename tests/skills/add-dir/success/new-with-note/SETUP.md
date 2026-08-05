# Scenario

**Feature**: add new dir with --note

```
Args include --note; stored note matches
```

## Preconditions

- Existing directory; --note provided.

## Steps

1. Args: --add-dir DIR --note text.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Note = "my personal skills"
	req.Args = []string{"--add-dir", req.SkillRootA, "--note", req.Note}
	return nil
}

```
