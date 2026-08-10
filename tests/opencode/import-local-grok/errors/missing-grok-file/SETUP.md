# Scenario

**Feature**: missing grok auth file returns error.

```go
import (
	"testing"

	"github.com/xhd2015/doctest/session"
)

import "path/filepath"

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.GrokAuthPath = filepath.Join(t.TempDir(), "does-not-exist", "auth.json")
	return nil
}```
