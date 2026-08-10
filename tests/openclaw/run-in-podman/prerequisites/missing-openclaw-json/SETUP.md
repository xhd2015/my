# Scenario

**Feature**: run-in-podman requires `<data-dir>/openclaw.json`.

```
my openclaw run-in-podman --data-dir <dir-without-json> -> stderr mentions openclaw.json, exit 1
```

## Preconditions

- Data directory exists but lacks `openclaw.json`.

## Steps

1. Create empty data directory without config file.
2. Run command.

```go
import (
	"os"
	"path/filepath"
	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	dir := filepath.Join(t.TempDir(), "no-json")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	req.RunDataDir = abs
	return nil
}
```