# Scenario

**Feature**: add new dir without --note

```
added skill dir: <abs> on stdout; skills.json entry
```

## Preconditions

- Fresh config; existing directory.

## Steps

1. Args: --add-dir <abs>.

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
