# Scenario

**Feature**: `--install-grok` errors when the gateway container is not running.

## Steps

1. Ensure container is not running.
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
	return nil
}
```