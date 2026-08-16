# Scenario

**Feature**: installer errors when fzf is not on PATH; rc unchanged

```
LookPath(fzf) fail + existing .bash_profile -> same missing error as --fzf; Bash rc bytes unchanged
```

## Steps

1. Create empty `.bash_profile` under HomeDir.
2. Force LookPath miss.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	p, err := writeHomeFile(req, ".bash_profile", "")
	if err != nil {
		return err
	}
	req.RcPath = p
	req.FzfMissing = true
	return snapshotPreRc(req)
}
```
