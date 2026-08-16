# Scenario

**Feature**: a different marked body is replaced in place

```
# prefix + stale Marked block + suffix
Caller -> Skills library -> updated verb; one marker pair; prefix/suffix kept
```

## Steps

1. Pre-seed `.bash_profile` with surrounding text and a stale marked region.

```go
import (
	"os"
	"testing"

	"github.com/xhd2015/doctest/session"
)

const staleProfile = `# kept-prefix
# >>> my skills fzf >>>
OLD_STALE_WIDGET
# <<< my skills fzf <<<
# kept-suffix
`

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	return os.WriteFile(req.RcPath, []byte(staleProfile), 0o644)
}
```
