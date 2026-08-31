# Scenario

**Feature**: `my skills` manages skill roots, discovery, resolve/show, config-only points, and agent `link`s.

```
# isolated ConfigDir + optional fake HomeDir; never process env / real $HOME
Caller -> skills.Run(args, Options{ConfigDir, HomeDir, Stdout, Stderr, DisplayEnv, LookPath}) -> skills.json / ~/.agents/skills link / bash rc + stdout/stderr
```

## Preconditions

- Isolated absolute `ConfigDir` under `t.TempDir()` (never real `~/.config/my`).
- No process environment mutation (`MY_CONFIG_DIR` / `t.Setenv` not used).
- `DisplayEnv` injected on Options for env-short leaves; never mutates process env.
- `HomeDir` injected on Options for bash-integration leaves (`t.TempDir()`); empty elsewhere (product `UserHomeDir`). Compile-RED until `Options.HomeDir` exists.
- Cwd is undetermined; all paths absolute.
- Product package: `github.com/xhd2015/my/internal/skills`.

## Steps

1. Create empty config directory on `req.ConfigDir`.
2. Leaf Setup builds fixtures, seeds `skills.json` when needed, sets `req.Args`.
3. Shared `Run` calls `skills.Run` in-process and reads post-run config.

## Context

- Config path: `<ConfigDir>/skills.json`.
- Valid skill = immediate child of a root containing readable `SKILL.md`.
- Nested skills not supported.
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
