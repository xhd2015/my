# Scenario

```
--list-dirs shows registered root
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
	root := filepath.Join(t.TempDir(), "tmpl-root")
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	req.TemplateRootA = mustAbs(root)
	req.Note = "prompt stubs"
	if err := seedTemplatesJSON(req.ConfigDir, &templatesFile{
		TemplateDirs: []templateDirEntry{
			{Path: req.TemplateRootA, Note: req.Note, AddedAt: nowRFC3339()},
		},
	}); err != nil {
		return err
	}
	req.Args = []string{"--list-dirs"}
	return nil
}
```
