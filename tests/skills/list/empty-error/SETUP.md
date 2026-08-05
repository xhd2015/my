# Scenario

**Feature**: no skill_dirs and no points → error + hint

```
empty registry -> error: no skill dirs registered + add-dir hint, exit 1
```

## Preconditions

- Missing or empty skills.json.

## Steps

1. Ensure no registry.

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
