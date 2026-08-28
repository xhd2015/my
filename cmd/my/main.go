package main

import (
	"fmt"
	"os"

	"github.com/xhd2015/my/internal/commands"
	"github.com/xhd2015/my/internal/files"
	"github.com/xhd2015/my/internal/openclaw"
	"github.com/xhd2015/my/internal/opencode"
	"github.com/xhd2015/my/internal/skills"
	"github.com/xhd2015/my/internal/templates"
)

func main() {
	args := os.Args[1:]
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" {
		fmt.Print(openclaw.TopHelp())
		return
	}

	switch args[0] {
	case "openclaw":
		os.Exit(openclaw.Run(args[1:]))
	case "opencode":
		os.Exit(opencode.Run(args[1:]))
	case "skills":
		os.Exit(skills.Run(args[1:], skills.Options{}))
	case "templates":
		os.Exit(templates.Run(args[1:], templates.Options{}))
	case "files":
		os.Exit(files.Run(args[1:], files.Options{}))
	case "commands":
		os.Exit(commands.Run(args[1:], commands.Options{}))
	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n", args[0])
		os.Exit(1)
	}
}
