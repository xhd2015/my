# Scenario

**Feature**: `--import-local-grok` errors when the grok auth file is missing.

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
	req.RunDataDir = copyFixtureDir(t, filepath.Join(d.DOCTEST_ROOT, "run-in-podman", "testdata", "with-token"))
	req.GrokAuthPath = filepath.Join(t.TempDir(), "missing-grok-auth.json")
	return nil
}
```