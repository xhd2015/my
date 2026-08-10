# Scenario

**Feature**: `--status` prints gateway URLs and info for a running container.

## Steps

1. Seed a running container with a known mounted data dir.
2. Run `my openclaw run-in-podman --status`.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Subcommand = "run-in-podman"
	req.Status = true
	req.RunDataDir = fixtureDataDir(t, d, "with-token")
	req.PodmanContainerDataDir = req.RunDataDir
	return markContainerRunning(req, "openclaw-gateway")
}
```