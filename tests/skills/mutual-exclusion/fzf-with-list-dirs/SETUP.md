# Scenario

**Feature**: `--fzf` and `--list-dirs` together invalid

```
Args [--fzf, --list-dirs] -> error
```

## Steps

1. Set Args.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{"--fzf", "--list-dirs"}
	return nil
}
```
