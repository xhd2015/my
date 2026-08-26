# Scenario

```
--add-dir registers new root with note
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
	root := filepath.Join(t.TempDir(), "new-root")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	req.TemplateRootA = mustAbs(root)
	req.Note = "prompt stubs"
	req.Args = []string{"--add-dir", req.TemplateRootA, "--note", req.Note}
	return nil
}
```
