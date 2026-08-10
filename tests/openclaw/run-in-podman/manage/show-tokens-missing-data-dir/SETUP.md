# Scenario

**Feature**: `--show-tokens` requires `--data-dir` when no gateway container is running.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Subcommand = "run-in-podman"
	req.ShowTokens = true
	return nil
}
```