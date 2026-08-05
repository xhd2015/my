# Scenario

**Feature**: CRITICAL: point-to never creates/copies/symlinks under TO-DIR

```
snapshot TO-DIR before/after; listings identical
```

## Preconditions

- Valid skill dir with only SKILL.md.

## Steps

1. Record PreListing; --point-to; Run captures PostListing.

```go
import (
	"path/filepath"
	"testing"

	"github.com/xhd2015/doctest/session"
)

func Setup(t *testing.T, d *session.Doctest, req *Request) error {
	_ = d
	dir := filepath.Join(t.TempDir(), "skill-fs")
	if err := writeSkillDir(dir, "---\nname: x\n---\nkeep\n"); err != nil {
		return err
	}
	// add a nested marker file to make listing non-trivial
	// (only SKILL.md is required; keep flat)
	req.ToDir = mustAbs(dir)
	req.SkillDir = req.ToDir
	req.SnapshotOf = req.ToDir
	req.PreListing = listRelPaths(req.ToDir)
	req.Args = []string{req.SkillName, "--point-to", req.ToDir}
	return nil
}

```
