# Scenario

**Feature**: `--point-to` and `--unpoint` mutually exclusive

```
Args [name, --point-to, dir, --unpoint] -> error
```

## Preconditions

- Both mutation flags set.

## Steps

1. Set Args with both flags.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	// dir need not exist for parse/mutex failure, but provide a path string
	req.ToDir = mustAbs(filepath.Join(t.TempDir(), "x"))
	req.SkillName = "n"
	req.Args = []string{req.SkillName, "--point-to", req.ToDir, "--unpoint"}
	return nil
}

```
