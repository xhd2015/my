# Scenario

```
--remove-dir unknown root errors
```

```go
import (
	"os"
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	root := filepath.Join(t.TempDir(), "unregistered")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	req.TemplateRootA = mustAbs(root)
	req.Args = []string{"--remove-dir", req.TemplateRootA}
	return nil
}
```
