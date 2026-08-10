# Scenario

**Feature**: first registration creates registry file with absolute path.

```
my openclaw add data-dir <new-dir> -> Config store (new entry, absolute path)
```

## Preconditions

- No prior registry file exists.
- Data directory exists.

## Steps

1. Run `my openclaw add data-dir <path>` without `--note`.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Note = ""
	return nil
}
```