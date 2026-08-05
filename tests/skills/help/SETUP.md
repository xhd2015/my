# Scenario

**Feature**: `my skills --help` / `-h` prints usage and exits 0

```
Caller -> skills.Run(--help|-h) -> usage on stdout, exit 0
```

## Preconditions

- No config required for help.

## Steps

1. Descendants set help flag args.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.SkillName = "help"
	return nil
}

```
