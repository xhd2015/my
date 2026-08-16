# Scenario

**Feature**: installer writes `.bashrc` when `.bash_profile` is absent

```
only $HomeDir/.bashrc exists -> Skills library appends Marked block there
```

## Steps

1. Create only `.bashrc` under HomeDir.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	p, err := writeHomeFile(req, ".bashrc", "export HISTCONTROL=ignoredups\n")
	if err != nil {
		return err
	}
	req.RcPath = p
	return nil
}
```
