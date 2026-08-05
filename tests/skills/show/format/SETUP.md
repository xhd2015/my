# Scenario

**Feature**: show output formats: full body vs --header

```
default: path blank body; --header: path blank frontmatter only
```

## Preconditions

- Known skill with/without frontmatter.

## Steps

1. Descendants choose --header and SKILL.md content.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Note = "format"
	return nil
}

```
