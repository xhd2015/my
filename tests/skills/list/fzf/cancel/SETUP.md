# Scenario

**Feature**: fzf cancel (Esc) exits 130 with empty stdout

```
RunFZF code=130, empty select -> exit 130, stdout empty
```

## Steps

1. Inherit fixture; inject cancel.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.FzfCode = 130
	req.FzfSelect = ""
	return nil
}
```
