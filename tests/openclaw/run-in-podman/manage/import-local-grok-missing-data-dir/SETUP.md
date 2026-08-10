# Scenario

**Feature**: `--import-local-grok` requires `--data-dir` when no gateway container is running.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Subcommand = "run-in-podman"
	req.ImportLocalGrok = true
	req.GrokAuthPath = filepath.Join(d.DOCTEST_ROOT, "run-in-podman", "manage", "import-local-grok", "testdata", "grok-auth.json")
	return nil
}
```