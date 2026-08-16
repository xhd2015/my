# Scenario

**Feature**: show output formats: full body vs --header

```
default: display path blank body; --header: display path blank frontmatter only
# display path = ShortEnv(SKILL.md) unless --expand-env → TildeHome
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
