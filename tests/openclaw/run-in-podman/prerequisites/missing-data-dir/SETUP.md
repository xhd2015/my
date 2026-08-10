# Scenario

**Feature**: run-in-podman rejects a non-existent data directory.

```
my openclaw run-in-podman --data-dir <missing> -> validation error, exit 1
```

## Preconditions

- `--data-dir` points to a path that does not exist.

## Steps

1. Set `req.RunDataDir` to a non-existent absolute path.
2. Run command.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.RunDataDir = filepath.Join(t.TempDir(), "missing-data-dir")
	return nil
}
```