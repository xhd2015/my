# Scenario

**Feature**: first install appends the marked block to `.bash_profile`

```
# profile has no markers and no trailing newline; unused .bashrc also exists
Caller -> Skills library -> append Marked block after ensuring \\n; .bashrc untouched
```

## Steps

1. Overwrite `.bash_profile` with content that lacks a trailing newline.
2. Create a sibling `.bashrc` that must stay untouched.

```go
import (
	"os"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	if err := os.WriteFile(req.RcPath, []byte("export FOO=1"), 0o644); err != nil {
		return err
	}
	p, err := writeHomeFile(req, ".bashrc", "export BAR=2\n")
	if err != nil {
		return err
	}
	req.OtherRcPath = p
	return nil
}
```
