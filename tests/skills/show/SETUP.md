# Scenario

**Feature**: show resolves skill name and prints SKILL.md (display: ShortEnv / `--expand-env` → TildeHome)

```
skills.Run([name, optional --header, optional --expand-env]) -> path + body or header
```

## Preconditions

- Config and skill fixtures per leaf.

## Steps

1. Descendants set resolve fixtures and Args.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.SkillName = ""
	return nil
}

```
