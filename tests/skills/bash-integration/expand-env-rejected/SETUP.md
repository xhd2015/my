# Scenario

**Feature**: `--expand-env` is invalid with `--bash-integration`

```
Caller -> Skills library [--fzf, --bash-integration, --expand-env] -> error mentioning both flags
```

## Steps

1. Add unused `--expand-env` to installer Args.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{"--fzf", "--bash-integration", "--expand-env"}
	return nil
}
```
