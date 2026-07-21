# Scenario

**Feature**: `--import-local-grok` errors when the grok auth file is missing.

```go
import (
	"github.com/xhd2015/doctest/session"
	"path/filepath"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	req.Subcommand = "run-in-podman"
	req.ImportLocalGrok = true
	req.RunDataDir = copyFixtureDir(t, filepath.Join(d.DOCTEST_ROOT, "run-in-podman", "testdata", "with-token"))
	req.GrokAuthPath = filepath.Join(t.TempDir(), "missing-grok-auth.json")
	return nil
}
```