# Scenario

**Feature**: `--stop` stops a running container.

## Steps

1. Seed running container in stub state.
2. Run `my openclaw run-in-podman --stop`.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Subcommand = "run-in-podman"
	req.Stop = true
	return markContainerRunning(req, "openclaw-gateway")
}
```