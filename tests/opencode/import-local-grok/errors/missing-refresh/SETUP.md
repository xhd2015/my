# Scenario

**Feature**: grok OIDC entry without refresh token fails.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	req.GrokAuthPath = copyFixture(t, d, "testdata/grok-auth-missing-refresh.json")
	return nil
}```
