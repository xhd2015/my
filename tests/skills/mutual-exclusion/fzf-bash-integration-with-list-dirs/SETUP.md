# Scenario

**Feature**: `--fzf --bash-integration` and `--list-dirs` together invalid

```
Args [--fzf, --bash-integration, --list-dirs] -> error; fake HomeDir rc unchanged
```

## Steps

1. Set conflicting Args; seed an rc under injectable HomeDir so a write would be visible.

```go
import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{"--fzf", "--bash-integration", "--list-dirs"}
	req.HomeDir = mustAbs(t.TempDir())
	req.RcPath = filepath.Join(req.HomeDir, ".bash_profile")
	req.PreRcBytes = []byte("# orig\n")
	return os.WriteFile(req.RcPath, req.PreRcBytes, 0o644)
}
```
