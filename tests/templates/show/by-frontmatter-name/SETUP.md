# Scenario

```
show by frontmatter name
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
		"brainstorm-sink.md": "---\nname: brainstorm sink\n---\nBODY\n",
	}); err != nil {
		return err
	}
	req.TemplateRootA = mustAbs(root)
	if err := seedTemplatesJSON(req.ConfigDir, &templatesFile{
		TemplateDirs: []templateDirEntry{{Path: req.TemplateRootA, AddedAt: nowRFC3339()}},
	}); err != nil {
		return err
	}
	req.Args = []string{"brainstorm sink"}
	return nil
}
```
