# Scenario

**Feature**: a lone start marker is a hard error; file is not rewritten

```
start marker only -> error broken markers; Bash rc bytes unchanged
```

## Steps

1. Write `.bash_profile` with the start marker and no end marker.
2. Snapshot bytes for the unchanged check.

```go
import (
	"os"
	"testing"

	"github.com/xhd2015/doctest/session"
)

const brokenProfile = `# kept
# >>> my skills fzf >>>
half
`

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	if err := os.WriteFile(req.RcPath, []byte(brokenProfile), 0o644); err != nil {
		return err
	}
	return snapshotPreRc(req)
}
```
