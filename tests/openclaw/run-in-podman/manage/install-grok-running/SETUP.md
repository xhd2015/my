# Scenario

**Feature**: `--install-grok` installs the Grok CLI inside the running gateway container.

## Steps

1. Seed running container.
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
	return markContainerRunning(req, "openclaw-gateway")
}
```