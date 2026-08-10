# Scenario

**Feature**: `--stop` warns when container is not running.

## Steps

1. Set `req.Subcommand = "run-in-podman"` and `req.Stop = true`.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Subcommand = "run-in-podman"
	req.Stop = true
	return nil
}
```