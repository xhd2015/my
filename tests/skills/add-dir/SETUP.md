# Scenario

**Feature**: `--add-dir <DIR>` registers a skill root

```
skills.Run([--add-dir, DIR, ...]) -> append/update skill_dirs
```

## Preconditions

- ConfigDir isolated.

## Steps

1. Descendants set DIR existence and --note.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	// Args completed by descendants
	req.Note = ""
	return nil
}

```
