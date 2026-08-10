# Scenario

**Feature**: add fails when the directory does not exist.

```
my openclaw add data-dir <missing> -> stderr path not found, exit 1
```

## Preconditions

- Target path does not exist on disk.

## Steps

1. Run `my openclaw add data-dir <missing-path>`.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

import "os"

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	if _, err := os.Stat(req.DataDirPath); !os.IsNotExist(err) {
		t.Fatalf("precondition: data dir must not exist before add: %v", err)
	}
	return nil
}
```