# `my skills` — Doc-Style Test Tree

L2 in-process tests for skill directory registry, resolve/show/point,
agent `link` symlinks under `$HomeDir/.agents/skills`, and
`--fzf --bash-integration` rc upsert. Harness calls
`github.com/xhd2015/my/internal/skills.Run` with injectable `ConfigDir`,
`HomeDir`, writers, and `DisplayEnv`. No process env mutation, no binary
build, no cwd changes, no real `$HOME` / fzf / bash.

## Version

0.0.2

# DSN (Domain Specific Notion)

**Participants**

- **Caller** — test harness invoking `skills.Run(args, opts)` (args are the tokens after `skills`).
- **Skills library** — package `internal/skills`; parses flags, mutates/reads config, discovers skills.
- **Config store** — `$ConfigDir/skills.json` (JSON indent 2 + trailing newline): `skill_dirs[]` and `points{}`.
- **Skill root** — absolute directory registered in `skill_dirs`; immediate children that contain `SKILL.md` are skills.
- **Skill directory** — a directory with readable `SKILL.md` (body + optional YAML frontmatter).
- **Skill file** — `filepath.Join(skillDir, "SKILL.md")`; list PATH and show first line display this file path.
- **Point map** — `points[name]` maps a stable name to an absolute skill directory path (config-only; no FS install).
- **Display path** — human-facing path in stdout/stderr:
  - default: `pathfmt.ShortEnv` / `ShortEnvFrom` (env `$VAR` prefixes, else tilde/abs; **not** cwd-relative `Short`)
  - `--expand-env`: `pathfmt.TildeHome` only (`~/…` / abs; no `$VAR`)
  - Config/FS paths stay absolute.
- **DisplayEnv** — injectable `Options.DisplayEnv []string` (`KEY=value`):
  - `nil` → production `ShortEnv` (`os.Environ`)
  - non-nil (including empty) → `ShortEnvFrom(path, DisplayEnv)`
- **HomeDir** — injectable `$HOME` for bash rc resolve and agent link root (`Options.HomeDir`; empty → `os.UserHomeDir`). Tests pass `t.TempDir()`, never the real home. Prefer `$HomeDir/.bash_profile` when that path is a file; else `$HomeDir/.bashrc` if that path is a file. Link installs under `$HomeDir/.agents/skills/<name>/SKILL.md`.
- **Marked block** — `# >>> my skills fzf >>>` … `# <<< my skills fzf <<<` in the chosen rc. Body defines the widget always; under `[[ $- == *i* ]]` it enables xterm modifyOtherKeys (`[>4;1m`) and binds Ctrl+; CSI sequences (`\e[27;5;59~`, `\e[59;5u`) to `my skills --fzf` (skips `bind` in non-interactive shells such as `bash -lc`). It does **not** bind `\C-;` (readline maps that to ESC). Inserts the selected raw absolute path at `READLINE_POINT`.

**Behaviors**

- **add-dir / remove-dir / list-dirs** — manage registered skill roots; human messages embed display paths; stored paths stay absolute. `--list-dirs` PATH stays the **root directory** (not SKILL.md).
- **list** — scan roots + points; print one display path per unique skill file (`dir/SKILL.md`; points: join pointed dir + SKILL.md). No NAME/SOURCE header. Dedup same absolute path. Footer `N skills`. Warn on missing roots with display path. Bare `my skills` (no args) = `--list`.
- **show `<name>`** — resolve; print `SKILL.md` **display** path + body (or `--header` frontmatter only). First line is always the skill file display path.
- **`--expand-env`** — global display flag: force `TildeHome` for all display paths. Valid with `--list`, `--list-dirs`, `<name>`, `--header`, `--fzf`. Invalid with `--bash-integration` and `link`.
- **`--fzf`** — list + interactive picker. Requires process **stdin** TTY and `fzf` on PATH. **Stdout TTY is not required.** Feeds shortened paths (no `N skills` footer). Prints the selected **absolute** path. Allowed with `--list` and `--expand-env`. Cancel → exit 130, empty stdout.
- **`--bash-integration`** — only valid with `--fzf`. Does not launch the picker, does not require a TTY, does not read `skills.json`. `LookPath("fzf")` or the same missing error as `--fzf` (rc unchanged). Resolve rc under HomeDir or `error: no bash rc file found (expected ~/.bash_profile or ~/.bashrc)` (create nothing). Upsert Marked block: none → append after ensuring a trailing newline (`installed bash integration in <abs>` + `hint: source <abs>  # or open a new shell`); both markers + byte-identical region → no write (`bash integration already installed: <abs>`, no hint); both + different body → replace that span (`updated bash integration in <abs>` + same hint); only one marker → no write (`error: broken my skills fzf markers in <abs>`, exit 1). Without `--fzf`: `error: --bash-integration is only valid with --fzf`. Same `--fzf` mutex vs `--list-dirs` / `--add-dir` / `--remove-dir` / skill name / `--header` / `--point-to` / `--unpoint`.
- **point-to / unpoint** — config association only; messages use display paths for dirs.
- **link** — filesystem symlink into `$HomeDir/.agents/skills/<name>/SKILL.md` (name = skill dir basename). Accepts `SKILL.md` or skill dir. Creates parent dir if needed. Already-correct symlink → stdout `already linked:` (exit 0). Wrong dest (regular file / other symlink) → hard `error:` (no clobber). `--dry-run` probes then prints `[dry-run] would mkdir` / `would ln -s` / `skip: already linked` (no mutate). `--color` / `--no-color` (global); conflict errors. `--expand-env` rejected with `link`. Does not touch `skills.json`.
- **help** — `-h` / `--help` usage (includes `--expand-env`, `--fzf`, `--bash-integration`, `link`, `--dry-run`, `--color`, `--no-color`); root action flags mutually exclusive with each other and with skill name.

## How to Run

```sh
doctest vet ./tests/skills
doctest test -v ./tests/skills
```

All leaves are unlabeled L2 in-process. **Classic TDD:** suite is **compile-RED** until
`skills.Options.HomeDir` exists (root `runOnce` assigns `HomeDir: req.HomeDir`; empty →
product `os.UserHomeDir`). After that field lands, behavioral RED remains for
`--bash-integration` leaves, inverted `list/fzf/stdout-not-tty` (stdout TTY no longer
required), help `--bash-integration` needles, and the new mutex leaf. Layer: **L2 only**
— no `go build` of `cmd/my`, no `t.Setenv` / `os.Setenv` / `t.Chdir`, no real `$HOME`.

## Decision Tree

```
operation (most-significant split)
├── help/
│   ├── long-flag                    (+ link, --dry-run, --color, --no-color in usage)
│   └── short-flag                   (+ link, --dry-run, --color, --no-color in usage)
├── list-dirs/
│   ├── empty
│   └── populated                    (PATH = root dir display)
├── list/
│   ├── empty-error
│   ├── bare-empty-error
│   ├── multi-root-discovery         (PATH = …/SKILL.md)
│   ├── bare-no-args
│   ├── missing-root-warns
│   ├── with-points-source           (same path dir+point → one line)
│   ├── point-outside-roots
│   ├── tilde-home-under-home
│   ├── env-short-skill-md           [new] $X/…/SKILL.md
│   ├── expand-env-tilde             [new] --expand-env → no $X
│   └── fzf/
│       ├── stdin-not-tty
│       ├── stdout-not-tty           (INVERT: picker proceeds; stdout TTY not required)
│       ├── fzf-missing
│       ├── select-short-path
│       ├── expand-env-select-abs
│       ├── cancel
│       └── empty-registry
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
│       ├── tilde-home-first-line
│       ├── env-short-first-line     [new]
│       └── expand-env-first-line    [new]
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
├── link/
│   ├── success/
│   │   ├── create-dir-and-link      (SKILL.md file arg; mkdir + symlink)
│   │   └── skill-dir-arg
│   ├── already-linked/
│   │   └── same-target              (stdout already linked:; FS unchanged)
│   ├── dry-run/
│   │   ├── would-create             ([dry-run] would mkdir / would ln -s)
│   │   └── skip-already             ([dry-run] skip: already linked)
│   ├── errors/
│   │   ├── path-missing
│   │   ├── missing-skill-md
│   │   ├── dest-regular-file
│   │   ├── dest-other-symlink
│   │   ├── missing-path-arg
│   │   └── color-conflict
│   └── color/
│       ├── force-on                 (--color → green ANSI)
│       └── force-off                (--no-color → no ESC)
├── bash-integration/
│   ├── without-fzf-flag
│   ├── expand-env-rejected
│   ├── fzf-missing
│   ├── neither-rc
│   ├── falls-back-bashrc
│   └── profile/                     (.bash_profile exists as a file)
│       ├── install-no-markers       (also prefers profile over existing .bashrc)
│       ├── already-installed        (SecondArgs; no hint)
│       ├── update-stale-block
│       └── broken-markers
└── mutual-exclusion/
    ├── list-with-name
    ├── list-and-list-dirs
    ├── add-dir-missing-arg
    ├── remove-dir-missing-arg
    ├── point-to-and-unpoint
    ├── fzf-with-name
    ├── fzf-with-list-dirs
    ├── fzf-bash-integration-with-list-dirs
    ├── link-with-list
    ├── link-with-expand-env
    └── dry-run-without-link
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
| list env-short skill md | `list/env-short-skill-md` |
| list expand-env tilde | `list/expand-env-tilde` |
| list fzf stdin not tty | `list/fzf/stdin-not-tty` |
| list fzf stdout not tty (picker proceeds) | `list/fzf/stdout-not-tty` |
| list fzf missing | `list/fzf/fzf-missing` |
| list fzf select | `list/fzf/select-short-path` |
| list fzf expand-env select | `list/fzf/expand-env-select-abs` |
| list fzf cancel | `list/fzf/cancel` |
| list fzf empty registry | `list/fzf/empty-registry` |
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
| show env-short first line | `show/format/env-short-first-line` |
| show expand-env first line | `show/format/expand-env-first-line` |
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
| mutex fzf+name | `mutual-exclusion/fzf-with-name` |
| mutex fzf+list-dirs | `mutual-exclusion/fzf-with-list-dirs` |
| mutex fzf+bash-integration+list-dirs | `mutual-exclusion/fzf-bash-integration-with-list-dirs` |
| mutex link+list | `mutual-exclusion/link-with-list` |
| mutex link+expand-env | `mutual-exclusion/link-with-expand-env` |
| mutex dry-run without link | `mutual-exclusion/dry-run-without-link` |
| link create dir and link | `link/success/create-dir-and-link` |
| link skill dir arg | `link/success/skill-dir-arg` |
| link already same target | `link/already-linked/same-target` |
| link dry-run would create | `link/dry-run/would-create` |
| link dry-run skip already | `link/dry-run/skip-already` |
| link path missing | `link/errors/path-missing` |
| link missing SKILL.md | `link/errors/missing-skill-md` |
| link dest regular file | `link/errors/dest-regular-file` |
| link dest other symlink | `link/errors/dest-other-symlink` |
| link missing path arg | `link/errors/missing-path-arg` |
| link color conflict | `link/errors/color-conflict` |
| link color force on | `link/color/force-on` |
| link color force off | `link/color/force-off` |
| bash-integration without --fzf | `bash-integration/without-fzf-flag` |
| bash-integration + --expand-env | `bash-integration/expand-env-rejected` |
| bash-integration fzf missing | `bash-integration/fzf-missing` |
| bash-integration neither rc | `bash-integration/neither-rc` |
| bash-integration fallback .bashrc | `bash-integration/falls-back-bashrc` |
| bash-integration install + prefer profile | `bash-integration/profile/install-no-markers` |
| bash-integration already installed | `bash-integration/profile/already-installed` |
| bash-integration update stale | `bash-integration/profile/update-stale-block` |
| bash-integration broken markers | `bash-integration/profile/broken-markers` |

```go
import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/xhd2015/doctest/session"
	"github.com/xhd2015/dot-pkgs/go-pkgs/pathfmt"
	"github.com/xhd2015/my/internal/skills"
)

// Request configures one in-process `skills.Run` invocation.
// ConfigDir / DisplayEnv / HomeDir are injected via Options — never process env or chdir.
type Request struct {
	ConfigDir string
	Args      []string

	// DisplayEnv is passed to skills.Options.DisplayEnv.
	// nil → product uses ShortEnv (os.Environ); non-nil (incl. empty) → ShortEnvFrom.
	// Env-short leaves set synthetic KEY=value prefixes (e.g. X=<abs>).
	DisplayEnv []string

	// HomeDir is passed to skills.Options.HomeDir.
	// Empty → product uses os.UserHomeDir. Compile-RED until Options.HomeDir exists
	// (same seam as DisplayEnv when that field was added).
	// Bash-integration and link leaves set a t.TempDir(); never the real home.
	HomeDir string

	// RcPath is the absolute bash rc file this leaf inspects.
	// When set, Run snapshots bytes after each skills.Run into Response.
	RcPath string

	// OtherRcPath is a sibling rc (e.g. unused .bashrc) that must stay untouched.
	OtherRcPath string

	// PreRcBytes is an optional leaf snapshot of RcPath before Run.
	PreRcBytes []byte

	// SecondArgs, when non-nil, runs a second skills.Run after the first
	// (same ConfigDir + DisplayEnv). Response reflects the second invocation.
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

	// EnvPrefix is the absolute path aliased as X=… in DisplayEnv for env-short leaves.
	EnvPrefix string

	// --fzf harness (L2; never spawn fzf). Empty TTY strings = production detect.
	StdinTTY    string // "yes" | "no" | ""
	StdoutTTY   string
	FzfHarness  bool   // inject LookPath + RunFZF
	FzfMissing  bool   // LookPath("fzf") fails
	FzfSelect   string // display line RunFZF returns
	FzfCode     int    // RunFZF exit code (0 default)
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

	FzfBin   string
	FzfLines []string

	// RcBytes is RcPath contents after the final skills.Run (nil if unset/unreadable).
	RcBytes []byte
	// FirstRcBytes is RcPath contents after the first skills.Run when SecondArgs is set.
	FirstRcBytes []byte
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

func runOnce(req *Request, resp *Response, args []string) (stdout, stderr string, code int) {
	var outB, errB bytes.Buffer
	opts := skills.Options{
		ConfigDir:  req.ConfigDir,
		HomeDir:    req.HomeDir, // compile-RED until skills.Options.HomeDir exists
		Stdout:     &outB,
		Stderr:     &errB,
		DisplayEnv: req.DisplayEnv,
		StdinIsTTY:  ttyFlag(req.StdinTTY),
		StdoutIsTTY: ttyFlag(req.StdoutTTY),
	}
	if req.FzfHarness || req.FzfMissing || req.FzfSelect != "" || req.FzfCode != 0 {
		opts.LookPath = func(name string) (string, error) {
			if name != "fzf" || req.FzfMissing {
				return "", os.ErrNotExist
			}
			return "/injected/fzf", nil
		}
		opts.RunFZF = func(bin string, lines []string) (string, int, error) {
			if resp != nil {
				resp.FzfBin = bin
				resp.FzfLines = append([]string(nil), lines...)
			}
			return req.FzfSelect, req.FzfCode, nil
		}
	}
	code = skills.Run(args, opts)
	return outB.String(), errB.String(), code
}

func Run(t *testing.T, d *session.Doctest, req *Request) (*Response, error) {
	t.Helper()
	_ = d
	if req.ConfigDir == "" {
		return nil, errString("ConfigDir is required")
	}

	resp := &Response{}
	stdout, stderr, code := runOnce(req, resp, req.Args)
	resp.Stdout = stdout
	resp.Stderr = stderr
	resp.ExitCode = code

	if req.SecondArgs != nil {
		resp.FirstStdout = stdout
		resp.FirstStderr = stderr
		resp.FirstExitCode = code
		resp.FirstRcBytes = readRcFile(req.RcPath)
		stdout, stderr, code = runOnce(req, resp, req.SecondArgs)
		resp.Stdout = stdout
		resp.Stderr = stderr
		resp.ExitCode = code
	}
	resp.RcBytes = readRcFile(req.RcPath)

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

func readRcFile(path string) []byte {
	if path == "" {
		return nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	return data
}

func mustAbs(path string) string {
	abs, err := filepath.Abs(path)
	if err != nil {
		return path
	}
	return abs
}

// displayPath is the expected human-facing form when --expand-env is on, or when
// no env alias applies (ShortEnv falls back to TildeHome). Config/FS stay absolute.
// Prefer this helper over bare abs in display asserts for tilde/abs forms.
func displayPath(path string) string {
	return pathfmt.TildeHome(path)
}

// displayPathFrom is the expected form under injectable DisplayEnv (non-nil),
// matching product ShortEnvFrom(path, env). Used by env-short leaves.
func displayPathFrom(path string, env []string) string {
	return pathfmt.ShortEnvFrom(path, env)
}

// skillMD returns the absolute skill file path listed/shown by the CLI.
func skillMD(skillDir string) string {
	return filepath.Join(skillDir, "SKILL.md")
}

// assertListPathsOnly fails if list stdout still has the NAME/SOURCE table.
func assertListPathsOnly(t *testing.T, stdout string) {
	t.Helper()
	if strings.Contains(stdout, "SOURCE") {
		t.Fatalf("list must not print SOURCE:\n%s", stdout)
	}
	first := stdout
	if i := strings.IndexByte(stdout, '\n'); i >= 0 {
		first = stdout[:i]
	}
	if strings.HasPrefix(first, "NAME") {
		t.Fatalf("list must not print NAME header:\n%s", stdout)
	}
}

```
