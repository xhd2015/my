# `my templates` — Doc-Style Test Tree

L2 in-process tests for prompt template registry (flat `.md` under roots),
list/show/add-dir/remove-dir, and `--fzf`. Harness calls
`github.com/xhd2015/my/internal/templates.Run` with injectable `ConfigDir`,
writers, and `DisplayEnv`. No process env mutation, no binary build, no cwd
changes, no real `$HOME` / fzf.

## Version

0.0.1

# DSN (Domain Specific Notion)

**Participants**

- **Caller** — test harness invoking `templates.Run(args, opts)`.
- **Templates library** — package `internal/templates`.
- **Config store** — `$ConfigDir/templates.json`: `template_dirs[]`.
- **Template root** — absolute directory registered in `template_dirs`; immediate `.md` children are templates.
- **Template file** — flat `root/name.md` with optional YAML frontmatter (`name`, `description`, `tags`) and body (clipboard payload for the macOS picker).
- **Display path** — same as skills (`ShortEnv` / `TildeHome` via `--expand-env`).

**Behaviors**

- **add-dir / remove-dir / list-dirs** — manage roots; stored paths absolute.
- **list** — print one display path per unique `.md`; footer `N templates`; warn on missing roots. Bare `my templates` = `--list`.
- **show `<name>`** — resolve by stem, frontmatter name, or unique stem prefix; print path + full file content.
- **`--fzf`** — list + picker; prints selected absolute path.
- **help** — `-h` / `--help`; root flags mutually exclusive.

## How to Run

```sh
doctest vet ./tests/templates
doctest test -v ./tests/templates
```

## Decision Tree

```
operation
├── help/
│   └── long-flag
├── list-dirs/
│   ├── empty
│   └── populated
├── list/
│   ├── empty-error
│   ├── bare-no-args
│   ├── discovery
│   └── missing-root-warns
├── add-dir/
│   ├── success
│   └── invalid-path-missing
├── remove-dir/
│   ├── registered
│   └── not-registered
├── show/
│   ├── by-stem
│   ├── by-frontmatter-name
│   └── not-found
└── mutual-exclusion/
    └── list-with-name
```

## Test Leaf Index

See decision tree above.

```go
import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/xhd2015/doctest/session"
	"github.com/xhd2015/dot-pkgs/go-pkgs/pathfmt"
	"github.com/xhd2015/my/internal/templates"
)

type Request struct {
	ConfigDir  string
	Args       []string
	DisplayEnv []string

	TemplateRootA string
	TemplateRootB string
	Note          string

	StdinTTY   string
	FzfHarness bool
	FzfMissing bool
	FzfSelect  string
	FzfCode    int
}

type Response struct {
	Stdout           string
	Stderr           string
	ExitCode         int
	TemplatesJSON    []byte
	TemplatesJSONPath string
	FzfBin           string
	FzfLines         []string
}

type templatesFile struct {
	TemplateDirs []templateDirEntry `json:"template_dirs"`
}

type templateDirEntry struct {
	Path    string `json:"path"`
	Note    string `json:"note"`
	AddedAt string `json:"added_at"`
}


func Run(t *testing.T, d *session.Doctest, req *Request) (*Response, error) {
	t.Helper()
	_ = d
	if req.ConfigDir == "" {
		return nil, errString("ConfigDir is required")
	}
	var outB, errB bytes.Buffer
	opts := templates.Options{
		ConfigDir:  req.ConfigDir,
		Stdout:     &outB,
		Stderr:     &errB,
		DisplayEnv: req.DisplayEnv,
		StdinIsTTY: ttyFlag(req.StdinTTY),
	}
	if req.FzfHarness || req.FzfMissing || req.FzfSelect != "" || req.FzfCode != 0 {
		opts.LookPath = func(name string) (string, error) {
			if name != "fzf" || req.FzfMissing {
				return "", os.ErrNotExist
			}
			return "/injected/fzf", nil
		}
		opts.RunFZF = func(bin string, lines []string) (string, int, error) {
			return req.FzfSelect, req.FzfCode, nil
		}
	}
	code := templates.Run(req.Args, opts)
	resp := &Response{
		Stdout:   outB.String(),
		Stderr:   errB.String(),
		ExitCode: code,
	}
	jsonPath := filepath.Join(req.ConfigDir, "templates.json")
	data, _ := os.ReadFile(jsonPath)
	resp.TemplatesJSON = data
	resp.TemplatesJSONPath = jsonPath
	return resp, nil
}

type errString string

func (e errString) Error() string { return string(e) }

func ttyFlag(s string) *bool {
	switch s {
	case "yes":
		t := true
		return &t
	case "no":
		t := false
		return &t
	default:
		return nil
	}
}

func writeTemplateFile(path, body string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(body), 0o644)
}

func makeTemplateRoot(root string, bodies map[string]string) error {
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	for name, body := range bodies {
		if !strings.HasSuffix(name, ".md") {
			name = name + ".md"
		}
		if err := writeTemplateFile(filepath.Join(root, name), body); err != nil {
			return err
		}
	}
	return nil
}

func seedTemplatesJSON(configDir string, f *templatesFile) error {
	if f == nil {
		f = &templatesFile{}
	}
	if f.TemplateDirs == nil {
		f.TemplateDirs = []templateDirEntry{}
	}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(configDir, "templates.json"), data, 0o644)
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

func displayPath(path string) string {
	return pathfmt.TildeHome(path)
}

func parseTemplatesJSON(data []byte) (*templatesFile, error) {
	if len(data) == 0 {
		return &templatesFile{}, nil
	}
	var f templatesFile
	if err := json.Unmarshal(data, &f); err != nil {
		return nil, err
	}
	return &f, nil
}
```
