# Scenario

**Feature**: re-import overwrites xai access/refresh, preserves other providers if any.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	req.GrokAuthPath = copyFixture(t, d, "testdata/grok-auth-valid.json")
	req.PreseedAuthJSON = []byte(`{"other":{"type":"api","key":"keep-me"}}`)
	req.SecondGrokPath = copyFixture(t, d, "testdata/grok-auth-valid-v2.json")
	return nil
}```
