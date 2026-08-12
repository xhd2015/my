# `my skills` — Doc-Style Test Tree

L2 in-process tests for skill directory registry and resolve/show/point operations.
Harness calls `github.com/xhd2015/my/internal/skills.Run` with injectable `ConfigDir`
and stdout/stderr writers. No process env mutation, no binary build, no cwd changes.

## Version

0.0.2

# DSN (Domain Specific Notion)

**Participants**

- **Caller** — test harness invoking `skills.Run(args, opts)` (args are the tokens after `skills`).
- **Skills library** — package `internal/skills`; parses flags, mutates/reads config, discovers skills.
- **Config store** — `$ConfigDir/skills.json` (JSON indent 2 + trailing newline): `skill_dirs[]` and `points{}`.
- **Skill root** — absolute directory registered in `skill_dirs`; immediate children that contain `SKILL.md` are skills.
- **Skill directory** — a directory with readable `SKILL.md` (body + optional YAML frontmatter).
- **Point map** — `points[name]` maps a stable name to an absolute skill directory path (config-only; no FS install).
- **Display path** — human-facing path string in stdout/stderr, produced by `pathfmt.TildeHome` (home → `~` only; **not** cwd-relative `pathfmt.Short`). Config/FS paths stay absolute.

**Behaviors**

- **add-dir / remove-dir / list-dirs** — manage registered skill roots in config; human messages embed display paths; stored paths stay absolute.
- **list** — scan roots + points; columns NAME, SOURCE (`dir`|`point`), PATH (display path); warn on missing roots with display path. Bare `my skills` (no args) is the same as `--list`.
- **show `<name>`** — resolve (points exact → basename / frontmatter name / unique prefix); print `SKILL.md` **display** path + body (or `--header` frontmatter only).
- **point-to / unpoint** — config association only; never create/copy/symlink under TO-DIR; do not print skill body when pointing; messages use display paths.
- **help** — `-h` / `--help` usage only (not bare); root flags mutually exclusive with each other and with skill name.

## How to Run

```sh
doctest vet ./tests/skills
doctest test -v ./tests/skills
```

All leaves are unlabeled L2 in-process. Phase 2 expects **RED** until product wraps human-facing
paths with `pathfmt.TildeHome` and go.mod requires+replaces `github.com/xhd2015/dot-pkgs/go-pkgs/pathfmt`.

Layer: **L2 only** — no `go build` of `cmd/my`, no `t.Setenv` / `os.Setenv` / `t.Chdir`.

## Decision Tree

```
operation (most-significant split)
├── help/
│   ├── long-flag
│   └── short-flag
├── list-dirs/
│   ├── empty
│   └── populated
├── list/
│   ├── empty-error
│   ├── bare-empty-error
│   ├── multi-root-discovery
│   ├── bare-no-args
│   ├── missing-root-warns
│   ├── with-points-source
│   ├── point-outside-roots
│   └── tilde-home-under-home
├── add-dir/
│   ├── success/
│   │   ├── new-without-note
│   │   └── new-with-note
│   ├── invalid-path/
│   │   ├── missing
│   │   └── not-directory
│   └── duplicate/
│       ├── warns-exit-zero
│       └── updates-note
├── remove-dir/
│   ├── registered
│   └── not-registered
├── show/
│   ├── resolve/
│   │   ├── exact-basename
│   │   ├── unique-prefix
│   │   ├── frontmatter-name
│   │   ├── not-found
│   │   ├── ambiguous-prefix
│   │   ├── multi-root-same-basename
│   │   ├── pointed-name-wins
│   │   └── stale-point-error
│   └── format/
│       ├── body-path-and-content
│       ├── header-with-frontmatter
│       ├── header-without-frontmatter
│       └── tilde-home-first-line
├── point-to/
│   ├── new-association
│   ├── already-same-path
│   ├── rebind-other-path
│   ├── missing-skill-md
│   ├── path-missing
│   ├── skill-md-file-arg
│   ├── filesystem-unchanged
│   └── outside-root-then-show
├── unpoint/
│   ├── exists
│   └── missing
└── mutual-exclusion/
    ├── list-with-name
    ├── list-and-list-dirs
    ├── add-dir-missing-arg
    ├── remove-dir-missing-arg
    └── point-to-and-unpoint
```

## Test Leaf Index

| Leaf | Path |
|------|------|
| help long | `help/long-flag` |
| help short | `help/short-flag` |
| list-dirs empty | `list-dirs/empty` |
| list-dirs populated | `list-dirs/populated` |
| list empty error | `list/empty-error` |
| list bare empty error | `list/bare-empty-error` |
| list multi-root | `list/multi-root-discovery` |
| list bare no args | `list/bare-no-args` |
| list missing root warns | `list/missing-root-warns` |
| list with points source | `list/with-points-source` |
| list point outside roots | `list/point-outside-roots` |
| list tilde-home under home | `list/tilde-home-under-home` |
| add-dir new no note | `add-dir/success/new-without-note` |
| add-dir new with note | `add-dir/success/new-with-note` |
| add-dir missing path | `add-dir/invalid-path/missing` |
| add-dir not directory | `add-dir/invalid-path/not-directory` |
| add-dir duplicate warns | `add-dir/duplicate/warns-exit-zero` |
| add-dir duplicate updates note | `add-dir/duplicate/updates-note` |
| remove-dir registered | `remove-dir/registered` |
| remove-dir not registered | `remove-dir/not-registered` |
| show exact basename | `show/resolve/exact-basename` |
| show unique prefix | `show/resolve/unique-prefix` |
| show frontmatter name | `show/resolve/frontmatter-name` |
| show not found | `show/resolve/not-found` |
| show ambiguous prefix | `show/resolve/ambiguous-prefix` |
| show multi-root same basename | `show/resolve/multi-root-same-basename` |
| show pointed name wins | `show/resolve/pointed-name-wins` |
| show stale point error | `show/resolve/stale-point-error` |
| show body path and content | `show/format/body-path-and-content` |
| show header with frontmatter | `show/format/header-with-frontmatter` |
| show header without frontmatter | `show/format/header-without-frontmatter` |
| show tilde-home first line | `show/format/tilde-home-first-line` |
| point-to new | `point-to/new-association` |
| point-to already same | `point-to/already-same-path` |
| point-to rebind | `point-to/rebind-other-path` |
| point-to missing SKILL.md | `point-to/missing-skill-md` |
| point-to path missing | `point-to/path-missing` |
| point-to SKILL.md file arg | `point-to/skill-md-file-arg` |
| point-to filesystem unchanged | `point-to/filesystem-unchanged` |
| point-to outside root then show | `point-to/outside-root-then-show` |
| unpoint exists | `unpoint/exists` |
| unpoint missing | `unpoint/missing` |
| mutex list+name | `mutual-exclusion/list-with-name` |
| mutex list+list-dirs | `mutual-exclusion/list-and-list-dirs` |
| mutex add-dir no arg | `mutual-exclusion/add-dir-missing-arg` |
| mutex remove-dir no arg | `mutual-exclusion/remove-dir-missing-arg` |
| mutex point-to+unpoint | `mutual-exclusion/point-to-and-unpoint` |

```go
import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"github.com/xhd2015/doctest/session"
	"github.com/xhd2015/dot-pkgs/go-pkgs/pathfmt"
	"github.com/xhd2015/my/internal/skills"
)

// Request configures one in-process `skills.Run` invocation.
// ConfigDir is injected via Options — never process env or chdir.
type Request struct {
	ConfigDir string
	Args      []string

	// SecondArgs, when non-nil, runs a second skills.Run after the first
	// (same ConfigDir). Response reflects the second invocation.
	SecondArgs []string

	// Fixture bookkeeping for asserts (absolute paths).
	SkillRootA string
	SkillRootB string
	SkillDir   string
	SkillName  string
	ToDir      string
	OtherDir   string
	Note       string
	SnapshotOf string
	PreListing []string
}

// Response captures library exit code, writers, and post-run config/FS state.
type Response struct {
	Stdout         string
	Stderr         string
	ExitCode       int
	SkillsJSON     []byte
	SkillsJSONPath string
	PostListing    []string

	// First* hold the first invocation when SecondArgs was set.
	FirstStdout   string
	FirstStderr   string
	FirstExitCode int
}

// skillsFile is the on-disk registry shape (subset used by tests).
type skillsFile struct {
	SkillDirs []skillDirEntry       `json:"skill_dirs"`
	Points    map[string]pointEntry `json:"points"`
}

type skillDirEntry struct {
	Path    string `json:"path"`
	Note    string `json:"note"`
	AddedAt string `json:"added_at"`
}

type pointEntry struct {
	Path    string `json:"path"`
	AddedAt string `json:"added_at"`
}

func runOnce(configDir string, args []string) (stdout, stderr string, code int) {
	var outB, errB bytes.Buffer
	code = skills.Run(args, skills.Options{
		ConfigDir: configDir,
		Stdout:    &outB,
		Stderr:    &errB,
	})
	return outB.String(), errB.String(), code
}

func Run(t *testing.T, d *session.Doctest, req *Request) (*Response, error) {
	t.Helper()
	_ = d
	if req.ConfigDir == "" {
		return nil, errString("ConfigDir is required")
	}

	stdout, stderr, code := runOnce(req.ConfigDir, req.Args)
	resp := &Response{
		Stdout:   stdout,
		Stderr:   stderr,
		ExitCode: code,
	}

	if req.SecondArgs != nil {
		resp.FirstStdout = stdout
		resp.FirstStderr = stderr
		resp.FirstExitCode = code
		stdout, stderr, code = runOnce(req.ConfigDir, req.SecondArgs)
		resp.Stdout = stdout
		resp.Stderr = stderr
		resp.ExitCode = code
	}

	jsonPath := filepath.Join(req.ConfigDir, "skills.json")
	data, _ := os.ReadFile(jsonPath)
	resp.SkillsJSON = data
	resp.SkillsJSONPath = jsonPath
	if req.SnapshotOf != "" {
		resp.PostListing = listRelPaths(req.SnapshotOf)
	}
	return resp, nil
}

type errString string

func (e errString) Error() string { return string(e) }

func parseSkillsJSON(data []byte) (*skillsFile, error) {
	if len(data) == 0 {
		return &skillsFile{Points: map[string]pointEntry{}}, nil
	}
	var f skillsFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	if f.Points == nil {
		f.Points = map[string]pointEntry{}
	}
	return &f, nil
}

// writeSkillDir creates dir/SKILL.md with body (and optional frontmatter block body).
func writeSkillDir(dir, body string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(body), 0o644)
}

// makeSkillRoot creates a root with named child skills; bodies map name→SKILL.md content.
func makeSkillRoot(root string, bodies map[string]string) error {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	for name, body := range bodies {
		if err := writeSkillDir(filepath.Join(root, name), body); err != nil {
			return err
		}
	}
	return nil
}

func seedSkillsJSON(configDir string, f *skillsFile) error {
	if f == nil {
		f = &skillsFile{Points: map[string]pointEntry{}}
	}
	if f.Points == nil {
		f.Points = map[string]pointEntry{}
	}
	if f.SkillDirs == nil {
		f.SkillDirs = []skillDirEntry{}
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(configDir, "skills.json"), data, 0o644)
}

func listRelPaths(root string) []string {
	var out []string
	_ = filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil || path == root {
			return nil
		}
		rel, relErr := filepath.Rel(root, path)
		if relErr != nil {
			return nil
		}
		// Record type: path + " ->" for symlink, "/" for dir
		if info.Mode()&os.ModeSymlink != 0 {
			out = append(out, rel+" ->")
		} else if info.IsDir() {
			out = append(out, rel+"/")
		} else {
			out = append(out, rel)
		}
		return nil
	})
	sort.Strings(out)
	return out
}

func nowRFC3339() string {
	return time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC).Format(time.RFC3339)
}

func mustAbs(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return abs
}

// displayPath is the expected human-facing form for path embeds in skills CLI
// stdout/stderr. Config storage and FS checks stay absolute.
// Prefer this helper (or pathfmt.TildeHome directly) over bare abs in display asserts.
// Note: module must require+replace github.com/xhd2015/dot-pkgs/go-pkgs/pathfmt
// (implementer wires go.mod); compile RED until then is classic TDD.
func displayPath(path string) string {
	return pathfmt.TildeHome(path)
}

```
