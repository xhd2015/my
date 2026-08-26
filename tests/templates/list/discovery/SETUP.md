# Scenario

```
--list discovers flat .md under root
```

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	root := filepath.Join(t.TempDir(), "root")
	if err := makeTemplateRoot(root, map[string]string{
		"a.md": "/brainstorm A\n",
		"b.md": "/brainstorm B\n",
	}); err != nil {
		return err
	}
	// nested dir must be ignored
	if err := makeTemplateRoot(filepath.Join(root, "nested"), map[string]string{
		"ignored.md": "nope\n",
	}); err != nil {
		return err
	}
	req.TemplateRootA = mustAbs(root)
	if err := seedTemplatesJSON(req.ConfigDir, &templatesFile{
		TemplateDirs: []templateDirEntry{{Path: req.TemplateRootA, AddedAt: nowRFC3339()}},
	}); err != nil {
		return err
	}
	req.Args = []string{"--list"}
	return nil
}
```
