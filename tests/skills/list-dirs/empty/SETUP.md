# Scenario

**Feature**: empty registry soft message

```
empty skills.json / missing file -> stdout (no skill dirs registered)
```

## Preconditions

- No skills.json or empty skill_dirs.

## Steps

1. Ensure no registry file exists.

```go
import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	_ = os.Remove(filepath.Join(req.ConfigDir, "skills.json"))
	return nil
}

```
