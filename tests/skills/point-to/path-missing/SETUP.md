# Scenario

**Feature**: TO-DIR does not exist

```
missing path -> error exit 1
```

## Preconditions

- Path absent.

## Steps

1. --point-to missing.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.ToDir = mustAbs(filepath.Join(t.TempDir(), "missing-target"))
	req.Args = []string{req.SkillName, "--point-to", req.ToDir}
	return nil
}

```
