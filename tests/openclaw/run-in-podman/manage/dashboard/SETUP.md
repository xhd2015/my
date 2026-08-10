# Scenario

**Feature**: `--dashboard` opens authenticated dashboard URL.

## Steps

1. Copy `with-token` fixture.
2. Run `my openclaw run-in-podman --dashboard --data-dir <fixture>`.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Subcommand = "run-in-podman"
	req.Dashboard = true
	req.RunDataDir = copyFixtureDir(t, filepath.Join(d.DOCTEST_ROOT, "run-in-podman", "testdata", "with-token"))
	return nil
}
```