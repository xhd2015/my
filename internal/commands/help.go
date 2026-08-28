package commands

import (
	"fmt"
	"io"
)

const helpText = `Usage: my commands [options]

Manage shell command bookmarks for the insert picker.

With no options, lists registered commands (same as --list).

Flags (mutually exclusive root actions):
  --list                     List registered commands (default when bare)
  --fzf                      Interactive filter; prints selected command
  --add <COMMAND>            Register a shell command string
      --note <text>          Optional display note for --add
  --remove, --rm <COMMAND>   Unregister a command (drops usage)

Options:
  -h, --help                 Show this help

Config: $MY_CONFIG_DIR/commands.json (default ~/.config/my/commands.json)
`

func printHelp(w io.Writer) {
	fmt.Fprint(w, helpText)
}
