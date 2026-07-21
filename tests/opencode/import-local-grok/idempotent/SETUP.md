# Scenario

**Feature**: second import updates only `xai` credentials.

## Steps

1. First import from `grok-auth-valid.json`.
2. Second import from `grok-auth-valid-v2.json` via `SecondGrokPath`.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	req.GrokAuthPath = copyFixture(t, d, "testdata/grok-auth-valid.json")
	req.SecondGrokPath = copyFixture(t, d, "testdata/grok-auth-valid-v2.json")
	return nil
}```
