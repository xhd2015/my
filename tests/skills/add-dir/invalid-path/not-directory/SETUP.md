# Scenario

**Feature**: path is a file not a directory

```
DIR is a regular file -> error exit 1
```

## Preconditions

- Path exists as file.

## Steps

1. Write a file; --add-dir that file.

```go
import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	p := filepath.Join(t.TempDir(), "not-a-dir")
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		return err
	}
	req.SkillRootA = mustAbs(p)
	req.Args = []string{"--add-dir", req.SkillRootA}
	return nil
}

```
