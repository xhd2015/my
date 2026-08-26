# Scenario

```
--add-dir missing path errors
```

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	req.TemplateRootA = mustAbs(filepath.Join(t.TempDir(), "does-not-exist"))
	req.Args = []string{"--add-dir", req.TemplateRootA}
	return nil
}
```
