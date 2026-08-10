# Scenario

**Feature**: `--install-grok` skips apt bootstrap when curl is already in the container.

## Steps

1. Seed running container with curl present.
2. Run `my openclaw run-in-podman --install-grok`.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Subcommand = "run-in-podman"
	req.InstallGrok = true
	req.PodmanHasCurl = true
	return markContainerRunning(req, "openclaw-gateway")
}
```