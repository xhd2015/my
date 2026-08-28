# my

Personal CLI utilities for **OpenClaw** gateway management and **OpenCode** auth import.

Module: [`github.com/xhd2015/my`](https://github.com/xhd2015/my)

## Install

Requires Go 1.25+.

```sh
go install github.com/xhd2015/my/cmd/my@latest
```

Or from a checkout:

```sh
go install ./cmd/my
```

## Usage

```text
my <command> [options]

Commands:
  openclaw    OpenClaw data-dir registry and gateway launcher
  opencode    OpenCode auth import and utilities
  skills      Skill directory registry
  templates   Prompt template registry for quick copy-paste
  files       Path bookmarks for the insert picker
  commands    Shell command bookmarks for the insert picker
```

Run `my <command> --help` for command-specific help.

### `my commands`

Register shell command strings for the macOS ⌘⇧; Insert picker (copies the command on select).

```text
my commands --add 'kool iterm2 tab-set run services' --note "tab-set run services"
my commands --list
```

Config: `$MY_CONFIG_DIR/commands.json` (default `~/.config/my/commands.json`).

### `my templates`

Register directories of flat `.md` prompt stubs (optional YAML frontmatter + body).
The macOS ⌘⇧; Insert picker copies the **body** for templates (skills still copy the SKILL.md path).

```text
my templates --add-dir ~/…/ai/templates --note "prompt stubs"
my templates --list
my templates brainstorm-sink
```

Config: `$MY_CONFIG_DIR/templates.json` (default `~/.config/my/templates.json`).

### `my openclaw`

Registry and lifecycle for OpenClaw `.openclaw` data directories.

| Subcommand | Purpose |
|------------|---------|
| `add data-dir <path> [--note "…"]` | Register a data directory |
| `list` | List registered data directories |
| `run [options]` | Run or manage the gateway **on the host** |
| `run-in-podman [options]` | Run or manage the gateway **in Podman** |

#### Host gateway (`run`)

```text
my openclaw run [--data-dir PATH] [--port PORT]   # start (foreground)
my openclaw run --restart [--data-dir PATH]
my openclaw run --stop [--data-dir PATH]
my openclaw run --status [--data-dir PATH]
my openclaw run --import-local-grok [--data-dir PATH]
my openclaw run --test-slack [--slack-channel name|id]
```

- Default port starts at **18789** (auto-bumps when busy unless you pass an explicit `--port`).
- `--data-dir` is optional when exactly one registered gateway is already running.
- Needs `openclaw` on `PATH` (offers `npm install -g openclaw@latest` interactively when missing).

#### Podman gateway (`run-in-podman`)

```text
my openclaw run-in-podman --data-dir PATH [--port PORT] [--rebuild]
my openclaw run-in-podman --stop
my openclaw run-in-podman --restart [--data-dir PATH]
my openclaw run-in-podman --status | --logs | --show-tokens | --dashboard
my openclaw run-in-podman --export-settings ./openclaw-settings.zip
my openclaw run-in-podman --import-local-grok | --install-grok
my openclaw run-in-podman --install-slack-plugin | --doctor-slack | --test-slack
my openclaw run-in-podman --exec <command...>
```

- Default container name: `openclaw-gateway`
- Builds/uses local image `my-openclaw:local` from an embedded Containerfile
- Auto-starts the Podman machine on macOS when needed

#### Gateway token

Resolved from, in order:

1. `gateway.auth.token` in `<data-dir>/openclaw.json`
2. `OPENCLAW_GATEWAY_TOKEN` in `<data-dir>/.env`

### `my opencode`

```text
my opencode --import-local-grok   # import ~/.grok OIDC credentials into OpenCode auth.json
```

## Configuration

| Variable | Meaning |
|----------|---------|
| `MY_CONFIG_DIR` | Override config root (default platform user config). OpenClaw registry lives at `$MY_CONFIG_DIR/openclaw.json`. |
| `MY_OPENCLAW_INSTALL_ANSWER` | Non-interactive answer for the openclaw install prompt (`y` / `n`). |

Per data dir, local gateway bookkeeping is stored at:

```text
<data-dir>/.my/gateway.json
```

## Development

```sh
# Unit tests
go test ./...

# Doc-style tests (requires doctest on PATH)
doctest test -v --label-all ./tests/...
```

CI (`.github/workflows/test.yml`) runs `go test ./...` and `doctest test -v --label-all ./...`.

### Layout

```text
cmd/my/              CLI entrypoint
internal/openclaw/   OpenClaw registry, host + Podman launchers, Grok/Slack helpers
internal/opencode/   OpenCode Grok import
tests/               doctest trees (openclaw, opencode)
```

## License

See repository for license terms (if any). Private personal tooling by default.
