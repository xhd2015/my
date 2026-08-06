# Go Best Practice Review — `github.com/xhd2015/my`

**Date:** 2026-08-06  
**Scope:** Codebase structure, CLI design, flags handling, package layout  
**Lens:** [go-best-practice](https://github.com/xhd2015) topics — `flags-parsing` (incl. subcommand / cut / types), `cli` (UX, dry-run, streaming, skill-cli), `cmd-exec`, `go-embed-assets`, `kool-create` (applicability only)  
**Status:** Review only — no functional fixes applied.

---

## Executive summary

`my` is a multi-command personal CLI (`openclaw`, `opencode`, `skills`) with a thin `cmd/my` entrypoint and logic under `internal/`. Strengths include solid host/Podman doctests, command preview before side effects, and a clean `//go:embed` of the Podman Containerfile.

The main gaps versus go-best-practice are:

1. **Incorrect shared `less-flags` builder** (re-entrant flag parse will mis-bind targets).
2. **Actions encoded as mutually exclusive booleans** on `run` / `run-in-podman` instead of word subcommands (or a disciplined cut/action split).
3. **Inconsistent flag stacks** — openclaw uses less-flags; skills and opencode hand-roll parsers.
4. **External commands** use ad-hoc `os/exec` + home-grown preview instead of `xgo/support/cmd`.
5. **Monolithic `internal/openclaw`** mixing registry, host lifecycle, Podman, Grok, Slack, and export.
6. **Docs/help drift** (README vs top help; product tagline wrong).

---

## Project snapshot

| Area | Observation |
|------|-------------|
| Module | `github.com/xhd2015/my`, Go 1.25.10 |
| Entry | `cmd/my/main.go` — manual top-level switch |
| Packages | `internal/openclaw` (~6k LOC-scale surface), `internal/opencode`, `internal/skills` |
| Flags lib | `github.com/xhd2015/less-flags` **v1.0.0** (older than recipes that assume Cut / CollectParsedFlags) |
| Embed | `internal/openclaw/container` embeds `Containerfile` |
| Tests | Unit tests under packages; rich doctest trees under `tests/` |
| Scaffold | Not a kool-create app — `kool-create` largely N/A |

Command tree (actual binary):

```text
my
├── openclaw
│   ├── add data-dir <path> [--note]
│   ├── list
│   ├── run          [flag-actions: --stop|--restart|--status|…]
│   └── run-in-podman [flag-actions: --stop|--logs|--exec …|…]
├── opencode
│   └── --import-local-grok
└── skills
    └── flag-actions: --list|--list-dirs|--add-dir|… | <name> [--header|--point-to|--unpoint]
```

---

## Findings (ordered by severity)

### Critical / High

#### H1. Shared package-level `lessFlags` builder mutates across calls

**Topic:** `flags-parsing`  
**Where:** `internal/openclaw/flags.go`, used by `add.go`, `run.go`, `run_local.go`

```go
var lessFlags = lessflags.New()

// every parse path:
_, err := lessFlags.String(...).Bool(...).Help(...).Parse(args)
```

`less-flags` `Builder` **appends** `flagSpecs` on each chain method and never resets. Package-level helpers (`lessflags.String`, `lessflags.Bool`) intentionally start a **new** builder; reusing one `New()` instance is wrong.

**Effect:**

- First parse in a process works.
- A second parse (in-process re-entry, table tests, future library use) keeps **stale targets** (first matching `findFlagSpec` wins) and can bind flags to previous call’s variables or wrong help text.
- Different commands share the same builder (`add` vs `run` vs `run-in-podman`), so order of any multi-call usage corrupts the registry of flags.

**Recommended change:**

- Delete `var lessFlags`.
- Use fresh builders per parse site:

```go
remain, err := lessflags.String("--note", &note).
    Help("-h,--help", addHelpText).
    HelpNoExit().
    Parse(args[2:])
```

- Prefer this everywhere (matches go-best-practice examples).

---

#### H2. Lifecycle “actions” are boolean flags with manual mutual exclusion

**Topic:** `flags-parsing/subcommand`, `cli` UX  
**Where:** `internal/openclaw/run.go`, `run_local.go`, help strings

`run-in-podman` alone registers ~12 action-style bools/strings (`--stop`, `--restart`, `--logs`, `--status`, `--show-tokens`, `--dashboard`, `--import-local-grok`, `--install-grok`, `--install-slack-plugin`, `--test-slack`, `--doctor-slack`, `--resolve-slack-channel`, `--export-settings`) plus shared options, then:

```go
actionCount := 0
if stop { actionCount++ }
// … repeated for every action …
if actionCount > 1 {
    fmt.Fprintf(os.Stderr, "error: use only one action flag at a time\n")
    return 1
}
```

Same pattern on host `run` with fewer actions.

**Why it hurts:**

- Users cannot discover actions via `my openclaw run <tab>` / subcommand help the way `flags-parsing/subcommand` describes.
- Per-action help is bolted on (`runInPodmanHelpForArgs` only special-cases a few flags).
- Every new action grows parse + count + switch + help surface.
- Conflicts with the skill’s preferred shape: **word subcommands** with their own `lessflags.Parse` and **`--help` at every level**.

**Recommended change (preferred):** word subcommands under each runtime:

```text
my openclaw run start|stop|restart|status|import-local-grok|test-slack …
my openclaw run-in-podman start|stop|restart|status|logs|exec|…
```

Dispatch with `StopOnFirstArg` (or no top-level flags + first-arg switch), each handler owns its flags and help.

**Acceptable incremental alternative:** keep flag actions short-term, but:

- Factor “exactly one of these set” into a small helper.
- Ensure every action has dedicated `--help` (not only status / test-slack / export-settings).
- Document default (no action) as explicit `start` in help to reduce magic.

---

#### H3. `--exec` special-cased instead of less-flags `Cut`

**Topic:** `flags-parsing/cut`  
**Where:** `internal/openclaw/run.go` (`if args[0] == "--exec"`), `run_exec.go`

```go
if len(args) > 0 && args[0] == "--exec" {
    return runExec(args[1:])
}
```

Problems:

- `--exec` **must be first** (help even documents this).  
  `… --container-name X --exec sh` fails or is never parsed as cut body.
- Ignores shared options (`--container-name` hard-coded to default in `runExec`).
- Manual path diverges from the rest of the parser.

**Recommended change:**

1. Bump `less-flags` to a version with `Cut` (v1.0.2+; recipes document this API; go.mod currently pins **v1.0.0** without `Cut` in tree).
2. Parse once:

```go
var execArgs []string
_, err := lessflags.
    String("--container-name", &containerName).
    // … other shared options …
    Cut("--exec", &execArgs).
    Help("-h,--help", runInPodmanHelpText).
    HelpNoExit().
    Parse(args)
// if len(execArgs) > 0 → runExec with containerName
```

That matches the canonical `myapp [own-flags…] --exec <command> [args…]` recipe.

---

#### H4. Gateway token printed in full on command preview

**Topic:** `cli` UX / operational security (adjacent to `cmd-exec` Debug preview)  
**Where:** `internal/openclaw/command_preview.go` → `formatOpenclawCommand`

```go
"OPENCLAW_GATEWAY_TOKEN=" + shellQuote(token),
```

Every host openclaw launch/stop path prints `$ OPENCLAW_GATEWAY_TOKEN=<secret> openclaw …` to stderr.

**Recommended change:**

- Redact in preview: `OPENCLAW_GATEWAY_TOKEN=***` (or last 4 chars).
- Still pass the real token via `cmd.Env` / process env.
- Same policy for any other secrets in previews.

---

### Medium

#### M1. Inconsistent flag parsing across top-level commands

**Topic:** `flags-parsing`, `cli/skill-cli`  
**Where:** openclaw (less-flags), `internal/skills/run.go` (~100 lines manual loop), `internal/opencode/run.go` (manual switch)

| Package | Parser | Notes |
|---------|--------|--------|
| openclaw | less-flags (shared builder — see H1) | Good library choice, bad instance reuse |
| skills | Hand-rolled | Mutual exclusion is clear; duplicates equals-form / missing-value handling |
| opencode | Hand-rolled | Only one real flag today |

**Recommended change:**

- **skills:** adopt less-flags for root flags + positional skill name (`StopOnFirstArg` or remain args). Keep mutual-exclusion checks after parse (domain logic). Matches skill-cli “flag actions” style while removing custom argv walking.
- **opencode:** trivial less-flags parse with `Help` / `HelpNoExit`; room to grow without another switch.
- Align error phrasing (`error: …` / exit codes) across packages.

---

#### M2. Top-level dispatch is fine; openclaw help lives in the wrong “product” package

**Topic:** `flags-parsing/subcommand` (every level needs help)  
**Where:** `cmd/my/main.go`, `internal/openclaw/help.go` (`TopHelp`)

```go
// main.go
if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
    fmt.Print(openclaw.TopHelp())
}
```

Positives: empty args and `-h`/`--help` at root work; each of `openclaw` / `skills` / `opencode` has level help.

Issues:

- Root help text is owned by **`openclaw`** (`TopHelp()`), coupling the multi-command binary to one feature package.
- Tagline is wrong: `my — personal activity tracker` while README says OpenClaw/OpenCode utilities.
- README omits **`skills`** entirely and under-documents host vs Podman parity.

**Recommended change:**

- Move top-level help to `cmd/my` (or `internal/cli` / `internal/app`) — not `openclaw`.
- Fix tagline; list all three commands; keep “Run `my <command> --help`…”.
- Sync README Layout / Usage with reality (`internal/skills`, skills command, config path).

---

#### M3. External commands: ad-hoc `os/exec` instead of `xgo/support/cmd`

**Topic:** `cmd-exec`  
**Where:** `podman.go`, `command_preview.go`, `run_local.go` (npm), `run_install_slack_plugin.go`, `run_install_grok.go`, etc.

The project already implements the *spirit* of cmd-exec:

- Preview line before run (`printCommand` / `podmanRunPreviewed` / `openclawExecPreviewed*`)
- Stdout/stderr inheritance
- Env injection for state dir / token

But it reimplements what `github.com/xhd2015/xgo/support/cmd` provides:

```go
cmd.Debug().Env(...).Stdin(os.Stdin).Run("podman", args...)
out, err := cmd.Output("podman", "ps", ...)
```

**Recommended change:**

- Introduce a thin internal wrapper if needed (redacted env for H4; interactive `-it` for podman exec).
- Prefer `cmd.Debug()` for user-visible side effects; `cmd.Output` / quiet `cmd.Run` for probes (`machine info`, `ps`).
- Collapse duplicated `exec.Command` + env + multi-writer patterns in `command_preview.go`.

---

#### M4. No dry-run path for destructive / expensive operations

**Topic:** `cli/dry-run`  
**Where:** image rebuild, container stop/rm, import-local-grok, install-grok, npm global install, export-settings, skills point/unpoint

Preview printing shows the command but **always executes**. There is no `--dry-run` that shares one code path with a side-effect gate.

**Recommended change (where it pays off most):**

- `--dry-run` on: `run-in-podman` start/rebuild/stop, `import-local-grok`, skills `--point-to` / `--add-dir` (optional).
- One pipeline: build plan → print → `if !dryRun { apply }` (avoid a second dry-run-only function that drifts).

Not required on pure status/list/show paths.

---

#### M5. `internal/openclaw` is a god package; shared Grok auth pulled into opencode

**Topic:** package layout (general Go practice; skill `kool-create` only loosely related)  
**Where:** entire `internal/openclaw`; `internal/opencode/import_local_grok.go` imports `openclaw.ResolveGrokAuthPath` / `LoadGrokAuthEntry`

Concerns mixed in one package:

| Concern | Examples |
|---------|----------|
| CLI dispatch / help | `help.go`, `Run` |
| Registry / config | `registry.go`, `config.go` |
| Host gateway | `run_local*.go`, bookkeeping |
| Podman runtime | `podman.go`, `run_launch.go`, `image.go` |
| Grok OAuth / models | `grok_auth.go`, `import_local_grok*` |
| Slack | `slack*.go` |
| Settings export | `export_settings*.go` |

`opencode` depending on `openclaw` for **generic ~/.grok auth parsing** creates a reverse domain dependency (OpenCode → OpenClaw).

**Recommended change (incremental, no big-bang):**

```text
internal/
  cli/                 # top help, shared exit/error helpers (optional)
  grokauth/            # ResolveGrokAuthPath, LoadGrokAuthEntry (shared)
  openclaw/
    registry/
    host/              # local gateway
    podman/            # container runtime + embed consumer
    slack/
    …
  opencode/
  skills/
```

Or at minimum extract `internal/grokauth` so opencode does not import openclaw.

Keep `cmd/my` as the only `main` that wires commands (current pattern is good).

---

#### M6. Pinned `less-flags` v1.0.0 lags recipe capabilities

**Topic:** `flags-parsing` (cut, collect)  
**Where:** `go.mod`

Recipes and newer less-flags builds expose `Cut` and `CollectParsedFlags`. This module pins **v1.0.0**, which pushes the codebase toward manual special cases (H3).

**Recommended change:** `go get github.com/xhd2015/less-flags@latest` (or ≥ version with Cut), then adopt Cut for `--exec` and Collect only if you forward filtered argv to children.

---

#### M7. Flag-as-action help matrix is incomplete

**Topic:** `flags-parsing/subcommand` — help at every level  
**Where:** `runInPodmanHelpForArgs`

Only `--test-slack`, `--status`, and `--export-settings` get action-specific help when combined with `-h`. Other actions fall through to the giant default help. Host `run` has a single help blob for all actions.

**Recommended change:** After moving to word subcommands (H2), each subcommand’s `Help(...)` is automatic. Until then, either full action-specific texts or document that only the global help applies.

---

### Low

#### L1. `//go:embed` for Containerfile is appropriate

**Topic:** `go-embed-assets`  
**Where:** `internal/openclaw/container/embed.go`

```go
//go:embed Containerfile
var Containerfile []byte
```

This is the right pattern for a **small source asset** required at runtime (image build). Full `go-embed-assets` (placeholder + fat local bundle + GitHub release hydrate) is aimed at large generated UI/extension trees — **not required** here.

Minor polish:

- Keep embed package tiny (current approach is good).
- Document that `go install` of `cmd/my` always includes the Containerfile (no hydrate step).

---

#### L2. Port parsed as `string` rather than `int`

**Topic:** `flags-parsing/types`  
**Where:** `run.go` / `run_local.go` `--port`

String works but defers validation. Prefer `lessflags.Int("--port", &port)` (or `**int` if you need unset vs 0) and format when building argv. Aligns with type support in the skill.

---

#### L3. `add data-dir` nested word is awkward but documented

**Topic:** CLI UX  
**Where:** `add.go` — requires `data-dir` literal then path

```text
my openclaw add data-dir <path>
```

Works; alternatively `my openclaw add <path>` or `register` if you want fewer tokens. Low priority if docs stay accurate.

Note: flags only parse **after** the path (`args[2:]`), so `add data-dir --note x /path` fails. less-flags with path as remain arg after options would allow either order.

---

#### L4. README / layout / empty install stub

**Where:** `README.md`, `script/install/main.go` (empty `package main`), Layout section missing `skills`

**Recommended change (docs-only, safe to do anytime):**

- Document `skills`.
- Fix Layout tree.
- Remove or implement `script/install` (empty main confuses `go` tooling if ever included).
- Align product description with top help.

---

#### L5. `kool-create` not applicable

**Topic:** `kool-create`  

This is an existing multi-command CLI, not a greenfield react/go-react/electron scaffold. No kool-create action recommended. Optional future: if a web dashboard is added, consider kool-create only for that subproject — not for replacing this CLI.

---

#### L6. Color / streaming

**Topics:** `cli/color`, `cli/streaming`  

- No `--color` / `--no-color` / `NO_COLOR` policy — fine while output is plain text; adopt when adding ANSI.
- Long operations (podman build, npm install) already stream via inherited stdout/stderr — good vs buffering everything. Keep it that way when migrating to `cmd.Debug()`.

---

#### L7. skills flag-action design is closer to skill-cli than openclaw

**Topic:** `cli/skill-cli`  

`my skills` uses root flag actions (`--list`, `--add-dir`, …) and name + modifiers (`--header`, `--point-to`). That is closer to skill CLI packaging than openclaw’s lifecycle flags. The main skill-cli checklist (SKILL.md host, `--show`/`--install` tree) does **not** fully apply — this is a **skill directory manager**, not a skill content host. No need to force Shape 2/3 packaging onto it.

---

## Positive practices to keep

1. **Thin `cmd/my`** — dispatch only; logic in `internal/`.
2. **Help at command levels** — root, `openclaw`, `run`, `run-in-podman`, `skills`, `opencode` all answer `-h`/`--help` in some form.
3. **Command preview** before podman/openclaw side effects (aligns with cmd-exec Debug philosophy).
4. **Embedded Containerfile** + content hash for rebuild decisions (`image.go`) — sound.
5. **Doctest coverage** for registry, host run, podman, skills mutual exclusion — strong safety net for refactors (especially H1–H3).
6. **skills.Options** (ConfigDir, Stdout, Stderr) — good in-process testability; consider the same for openclaw after fixing the shared builder.
7. **Env overrides** for non-interactive install / tests (`MY_OPENCLAW_INSTALL_ANSWER`, `MY_CONFIG_DIR`, etc.).

---

## Recommended change backlog (grounded in topics)

| Priority | Change | Topics |
|----------|--------|--------|
| P0 | Replace shared `lessFlags` with per-call `lessflags.…` builders | flags-parsing |
| P0 | Redact secrets in command previews | cli / cmd-exec |
| P1 | Bump less-flags; implement `--exec` via `Cut` | flags-parsing/cut |
| P1 | Refactor `run` / `run-in-podman` actions → word subcommands (or staged plan) | flags-parsing/subcommand, cli |
| P2 | Migrate skills + opencode to less-flags | flags-parsing |
| P2 | Migrate external runs to `xgo/support/cmd` (+ thin preview/redact wrapper) | cmd-exec |
| P2 | Extract `grokauth` (or similar); stop opencode→openclaw import | package layout |
| P3 | Optional `--dry-run` on destructive paths | cli/dry-run |
| P3 | Move TopHelp out of openclaw; fix tagline; update README | cli, docs |
| P3 | `--port` as int; optional add-flag order fix | flags-parsing/types |
| — | Keep Containerfile embed as-is | go-embed-assets |
| — | No kool-create migration | kool-create N/A |

---

## Suggested target CLI shape (illustrative)

Not mandatory naming — direction only:

```text
my [--help]
my openclaw [--help]
my openclaw add <path> [--note …]
my openclaw list
my openclaw run start [--data-dir] [--port]
my openclaw run stop|restart|status|import-local-grok|test-slack …
my openclaw podman start [--data-dir] [--rebuild] [--port] [--container-name]
my openclaw podman stop|restart|status|logs|dashboard|…
my openclaw podman exec [--container-name] -- <cmd>…   # or Cut(--exec)
my opencode import-local-grok   # word form; keep --import-local-grok alias if desired
my skills --list | --add-dir … | <name> [--header]
```

Host and Podman stay separate (current `run` vs `run-in-podman` is a good split); only the **action encoding** should change.

---

## Out of scope / not flagged as skill violations

- Business correctness of Slack API, SQLite export quarantine, port bump algorithms (beyond CLI/package concerns).
- Doctest design quality (separate skill: doctest-review).
- Whether Podman-on-mac machine auto-start env gate is right product behavior.

---

## Conclusion

The project already depends on **less-flags** and practices **preview-before-exec**, which are aligned with go-best-practice. The highest-impact improvements are: **fix less-flags usage (no shared builder)**, **stop encoding a subcommand tree as mutually exclusive booleans**, **Cut for `--exec`**, **redact tokens in previews**, and **split package boundaries** so OpenCode/Grok auth are not openclaw-owned. Docs/help consistency and optional dry-run/cmd-exec migration follow naturally once the CLI surface is stabilized.

No code fixes were implemented as part of this review (per request).
