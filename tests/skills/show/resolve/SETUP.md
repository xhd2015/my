# Scenario

**Feature**: resolve order: points, exact basename, frontmatter name, unique prefix

```
name resolution paths -> success, not found, or ambiguous
```

## Preconditions

- Skill fixtures under registered roots and/or points.

## Steps

1. Build roots; set skill name Args.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	// marker that we are in resolve branch
	req.Note = "resolve"
	return nil
}

```
