# Scenario

**Feature**: bare `my skills` with empty registry errors like `--list`

```
empty registry, Args=[] -> error: no skill dirs registered + add-dir hint, exit 1
```

## Preconditions

- Missing or empty skills.json (root Setup creates empty ConfigDir with no skills.json).
- Parent list Setup sets Args to `--list`; this leaf overrides to empty args.

## Steps

1. Override Args to bare `[]` (no `--list`); empty registry from parent ConfigDir.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{} // bare: override parent --list
	return nil
}
```
