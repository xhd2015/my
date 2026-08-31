# Scenario

**Feature**: source path missing

```
link /no/such/SKILL.md -> error: path not found
```

## Preconditions

- Path does not exist.

## Steps

1. Args link missing path.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.ToDir = filepath.Join(t.TempDir(), "missing", "SKILL.md")
	req.Args = []string{"link", req.ToDir}
	return nil
}
```
