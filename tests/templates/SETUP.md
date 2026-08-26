# Scenario

**Feature**: `my templates` manages template roots and flat `.md` discovery.

```
Caller -> templates.Run(args, Options{ConfigDir, Stdout, Stderr, DisplayEnv}) -> templates.json + stdout/stderr
```

## Preconditions

- Isolated absolute `ConfigDir` under `t.TempDir()`.
- No process environment mutation.
- Product package: `github.com/xhd2015/my/internal/templates`.

## Steps

1. Create empty config directory on `req.ConfigDir`.
2. Leaf Setup builds fixtures, seeds `templates.json` when needed, sets `req.Args`.
3. Shared `Run` calls `templates.Run` in-process and reads post-run config.

## Context

- Config path: `<ConfigDir>/templates.json`.
- Valid template = immediate `.md` file under a registered root.
- Error style: stderr `error: …` / `warning: …`.

```go
import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	cfg := filepath.Join(t.TempDir(), "config")
	if err := os.MkdirAll(cfg, 0o755); err != nil {
		return err
	}
	req.ConfigDir = cfg
	return nil
}
```
