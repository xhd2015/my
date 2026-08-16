# Scenario

**Feature**: installer targets `$HomeDir/.bash_profile` when that path is a file

```
.bash_profile exists as a file -> Skills library upserts Marked block in that Bash rc
```

## Preconditions

- `$HomeDir/.bash_profile` exists as a file (empty until a leaf overwrites).

## Steps

1. Create empty `.bash_profile` and record `RcPath`.

```go
import (
	"os"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.RcPath = homeFile(req, ".bash_profile")
	return os.WriteFile(req.RcPath, nil, 0o644)
}
```
