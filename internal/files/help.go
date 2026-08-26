package files

import (
	"fmt"
	"io"
)

const helpText = `Usage: my files [options]

Manage path bookmarks for the insert picker (files or dirs; may not exist).

With no options, lists registered paths (same as --list).

Flags (mutually exclusive root actions):
  --list                     List registered paths (default when bare)
  --fzf                      Interactive filter; prints selected absolute path
  --add <PATH>               Register a file or directory path (need not exist)
      --note <text>          Optional display note for --add
  --remove, --rm <PATH>      Unregister a path (drops usage)
  --move, --mv <OLD> <NEW>   Relocate a registered path (keeps usage)

Display:
  --expand-env               Show ~/… paths instead of $VAR prefixes

Options:
  -h, --help                 Show this help

Config: $MY_CONFIG_DIR/files.json (default ~/.config/my/files.json)
`

func printHelp(w io.Writer) {
	fmt.Fprint(w, helpText)
}
