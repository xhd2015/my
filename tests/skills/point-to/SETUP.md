# Scenario

**Feature**: `<name> --point-to <TO-DIR>` is config-only association

```
skills.Run([name, --point-to, dir]) -> points[name]=dir; never mutate TO-DIR FS
```

## Preconditions

- Target skill directory with SKILL.md unless error leaf.

## Steps

1. Descendants set name, TO-DIR, seed state.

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
