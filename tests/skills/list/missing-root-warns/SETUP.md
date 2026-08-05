# Scenario

**Feature**: missing root warns and continues with other roots

```
one missing root path + one valid root -> warning stderr, still lists valid skills
```

## Preconditions

- Registry has gone path and live path.

## Steps

1. Seed missing abs path + valid root with skill-ok; --list.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	missing := mustAbs(filepath.Join(t.TempDir(), "does-not-exist-root"))
	live := filepath.Join(t.TempDir(), "live-root")
	if err := makeSkillRoot(live, map[string]string{
		"skill-ok": "# ok\n",
	}); err != nil {
		return err
	}
	req.SkillRootA = missing
	req.SkillRootB = mustAbs(live)
	return seedSkillsJSON(req.ConfigDir, &skillsFile{
		SkillDirs: []skillDirEntry{
			{Path: req.SkillRootA, AddedAt: nowRFC3339()},
			{Path: req.SkillRootB, AddedAt: nowRFC3339()},
		},
	})
}

```
