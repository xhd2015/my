package skills

import (
	"fmt"
	"io"
)

const helpText = `Usage: my skills [options] [<name>]

Manage skill directories and config-only name associations (points).

With no options and no <name>, lists discovered skills and points (same as --list).

Root flags (mutually exclusive with each other and with <name>):
  --list                     List skill SKILL.md paths (default when bare)
  --fzf                      Interactive filter (requires stdin tty + fzf); prints selected absolute path
      --bash-integration     Install bash Ctrl+; widget that runs my skills --fzf
  --list-dirs                List registered skill roots
  --add-dir <DIR>            Register a skill root directory
      --note <text>          Optional note for --add-dir
  --remove-dir <DIR>         Unregister a skill root directory

Skill operations:
  <name>                     Show skill SKILL.md (path + body)
  <name> --header            Show path + YAML frontmatter only
  <name> --point-to <TO-DIR> Point name to a skill directory (config only)
  <name> --unpoint           Remove a point association

Display:
  --expand-env               Show ~/… paths instead of $VAR prefixes

Options:
  -h, --help                 Show this help

Config: $MY_CONFIG_DIR/skills.json (default ~/.config/my/skills.json)
`

func printHelp(w io.Writer) {
	fmt.Fprint(w, helpText)
}
