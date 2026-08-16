# Scenario

**Feature**: long `--help` flag

```
skills.Run([--help]) -> usage mentions --list, --add-dir, --point-to, --bash-integration
```

## Preconditions

- Args are only --help.

## Steps

1. Set req.Args to --help.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{"--help"}
	return nil
}

```
