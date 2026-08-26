# Scenario

```
missing root warns; still lists other templates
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
	if err := makeTemplateRoot(root, map[string]string{"ok.md": "body\n"}); err != nil {
		return err
	}
	req.TemplateRootA = mustAbs(root)
	req.TemplateRootB = mustAbs(filepath.Join(t.TempDir(), "gone"))
	if err := seedTemplatesJSON(req.ConfigDir, &templatesFile{
		TemplateDirs: []templateDirEntry{
			{Path: req.TemplateRootA, AddedAt: nowRFC3339()},
			{Path: req.TemplateRootB, AddedAt: nowRFC3339()},
		},
	}); err != nil {
		return err
	}
	req.Args = []string{"--list"}
	return nil
}
```
