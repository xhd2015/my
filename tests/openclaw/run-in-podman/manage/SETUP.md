# Scenario

**Feature**: `run-in-podman` management actions (`--stop`, `--restart`, `--logs`, `--status`, `--show-tokens`, `--exec`, `--import-local-grok`, `--install-grok`) and already-running guard.

```
my openclaw run-in-podman --<action> -> Podman stub state -> stdout/stderr
```

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Subcommand = "run-in-podman"
	return nil
}
```