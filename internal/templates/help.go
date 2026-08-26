package templates

import (
	"fmt"
	"io"
)

const helpText = `Usage: my templates [options] [<name>]

Manage prompt template directories for quick copy-paste.

With no options and no <name>, lists discovered templates (same as --list).

Root flags (mutually exclusive with each other and with <name>):
  --list                     List template .md paths (default when bare)
  --fzf                      Interactive filter (requires stdin tty + fzf); prints selected absolute path
  --list-dirs                List registered template roots
  --add-dir <DIR>            Register a template root directory
      --note <text>          Optional note for --add-dir
  --remove-dir <DIR>         Unregister a template root directory

Template operations:
  <name>                     Show template (path + body)

Display:
  --expand-env               Show ~/… paths instead of $VAR prefixes

Options:
  -h, --help                 Show this help

Config: $MY_CONFIG_DIR/templates.json (default ~/.config/my/templates.json)

Each registered root may contain flat .md files. Optional YAML frontmatter:

  ---
  name: brainstorm sink
  description: Sink knowledge about X
  tags: [brainstorm]
  ---
  /brainstorm following ~/…/SINK.md, propose sink knowledge about X
`

func printHelp(w io.Writer) {
	fmt.Fprint(w, helpText)
}
