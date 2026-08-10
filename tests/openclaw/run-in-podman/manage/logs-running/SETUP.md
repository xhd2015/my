# Scenario

**Feature**: `--logs` shows container logs when running.

## Steps

1. Seed running container.
2. Run `my openclaw run-in-podman --logs`.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Subcommand = "run-in-podman"
	req.Logs = true
	return markContainerRunning(req, "openclaw-gateway")
}
```