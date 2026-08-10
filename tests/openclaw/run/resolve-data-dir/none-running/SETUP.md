# Scenario

**Feature**: registered data dirs exist but none are running — list dirs and exit 1.

## Steps

1. Seed registry with two absolute data-dir paths.
2. Do not write bookkeeping for any path.
3. Run `my openclaw run --status` without `--data-dir`.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	dirA := minimalDataDir(t, "registered-a")
	dirB := minimalDataDir(t, "registered-b")
	return seedRegistry(req, dirA, dirB)
}

```