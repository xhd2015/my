# Scenario

**Feature**: `deepseek` entry unchanged after xai import.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	req.GrokAuthPath = copyFixture(t, d, "testdata/grok-auth-valid.json")
	req.PreseedAuthJSON = []byte(`{
  "deepseek": {
    "type": "api",
    "key": "deepseek-secret-key"
  }
}`)
	return nil
}```
