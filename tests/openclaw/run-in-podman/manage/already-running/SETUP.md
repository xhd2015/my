# Scenario

**Feature**: start errors when container already running.

## Steps

1. Seed running container and valid data dir fixture.
2. Run start command.

```go
import (
	"github.com/xhd2015/doctest/session"
	"path/filepath"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	req.Subcommand = "run-in-podman"
	req.RunDataDir = copyFixtureDir(t, filepath.Join(d.DOCTEST_ROOT, "run-in-podman", "testdata", "with-token"))
	return markContainerRunning(req, "openclaw-gateway")
}
```