# Scenario

**Feature**: unpoint name not in points

```
missing -> error exit 1
```

## Preconditions

- Empty points.

## Steps

1. Args name --unpoint.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.SkillName = "never-pointed"
	req.Args = []string{req.SkillName, "--unpoint"}
	return nil
}

```
