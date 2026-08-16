# Scenario

**Feature**: `--list` (and bare no-args) discovers skills from roots and points

```
skills.Run([--list]) or skills.Run([]) -> one display path per unique …/SKILL.md + "N skills"
# default ShortEnv; --expand-env → TildeHome; no NAME/SOURCE header
```

## Preconditions

- ConfigDir isolated.
- DisplayEnv nil unless env-short leaves inject synthetic aliases.

## Steps

1. Set Args to --list by default; bare-* leaves override to `[]`; descendants seed roots/points.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.Args = []string{"--list"}
	return nil
}

```
