# Scenario

**Feature**: missing path error

```
DIR does not exist -> error stderr exit 1
```

## Preconditions

- Path does not exist.

## Steps

1. Use non-existent abs path.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.SkillRootA = mustAbs(filepath.Join(t.TempDir(), "no-such-dir"))
	req.Args = []string{"--add-dir", req.SkillRootA}
	return nil
}

```
