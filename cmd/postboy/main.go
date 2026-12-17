// Command postboy is a keyboard-driven terminal HTTP/API client.
package main

import (
	"fmt"
	"os"
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/dheeraj080/PostBoy/internal/config"
	"github.com/dheeraj080/PostBoy/internal/tui"
)

// Set at build time via -ldflags "-X main.version=... -X main.commit=... -X main.date=...".
var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

type globalFlags struct {
	dataDir string
	demo    bool
	version bool
	rest    []string
}

// parseGlobalFlags pulls the flags shared by every command out of args. They
// are accepted on either side of the subcommand; everything else is left in
// order for that subcommand to parse.
func parseGlobalFlags(args []string) (globalFlags, error) {
	var g globalFlags
	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--":
			g.rest = append(g.rest, args[i+1:]...)
			return g, nil
		case arg == "--data-dir" || arg == "-data-dir":
			if i+1 == len(args) {
				return g, fmt.Errorf("flag needs an argument: %s", arg)
			}
			i++
			g.dataDir = args[i]
		case strings.HasPrefix(arg, "--data-dir="):
			g.dataDir = strings.TrimPrefix(arg, "--data-dir=")
		case strings.HasPrefix(arg, "-data-dir="):
			g.dataDir = strings.TrimPrefix(arg, "-data-dir=")
		case arg == "--version" || arg == "-version":
			g.version = true
		case arg == "--demo":
			g.demo = true
		default:
			g.rest = append(g.rest, arg)
		}
	}
	return g, nil
}

func usage() {
	fmt.Printf(`PostBoy - terminal HTTP client

Usage:
  postboy [flags]                    start the TUI
  postboy [flags] import <file>      import a Postman v2.1 collection
  postboy run [flags] <collection>   execute a saved collection headlessly
  postboy config validate            check config.json and collections.json
  postboy completion <shell>         print a shell completion script
  postboy help                       show this help
  postboy version                    print version information

Global flags (before or after the subcommand):
  --data-dir DIR   config/history directory (default %s)
  --demo           start the TUI with canned data; no disk, keychain or network
  --version        print version information and exit

Run the TUI with no arguments. Use "postboy run --help" for runner flags.
Shells supported by "completion": bash, zsh, fish, powershell.
`, config.Dir())
}

func printVersion() {
	fmt.Printf("postboy %s (commit %s, built %s)\n", version, commit, date)
}

func isHelp(arg string) bool {
	return arg == "--help" || arg == "-help" || arg == "-h"
}

func main() {
	g, err := parseGlobalFlags(os.Args[1:])
	if err != nil {
		fmt.Fprintf(os.Stderr, "postboy: %v\n", err)
		os.Exit(2)
	}
	if g.version {
		printVersion()
		return
	}
	if len(g.rest) > 0 && isHelp(g.rest[0]) {
		usage()
		return
	}

	dir := g.dataDir
	if dir == "" {
		dir = config.Dir()
	}
	if g.demo {
		// Demo mode never touches the filesystem.
		dir = ""
	}

	if len(g.rest) > 0 {
		switch g.rest[0] {
		case "help":
			usage()
			return
		case "version":
			printVersion()
			return
		case "completion":
			if err := printCompletion(g.rest[1:]); err != nil {
				fmt.Fprintf(os.Stderr, "postboy: %v\n", err)
				os.Exit(2)
			}
			return
		case "run":
			os.Exit(runCmdWithDir(g.rest[1:], dir))
		case "config":
			os.Exit(configCmd(g.rest[1:], dir))
		case "import":
			if len(g.rest) != 2 {
				fmt.Fprintln(os.Stderr, "usage: postboy import <collection.json>")
				os.Exit(2)
			}
			summary, err := tui.ImportFile(dir, g.rest[1])
			if err != nil {
				fmt.Fprintf(os.Stderr, "import failed: %v\n", err)
				os.Exit(1)
			}
			fmt.Println(summary)
			return
		default:
			if strings.HasPrefix(g.rest[0], "-") {
				fmt.Fprintf(os.Stderr, "unknown flag %q\n\n", g.rest[0])
			} else {
				fmt.Fprintf(os.Stderr, "unknown command %q\n\n", g.rest[0])
			}
			usage()
			os.Exit(2)
		}
	}

	p := tea.NewProgram(tui.New(tui.Options{Dir: dir, Version: version, Demo: g.demo}), tea.WithAltScreen())
	final, err := p.Run()
	if m, ok := final.(tui.Model); ok {
		m.Close()
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "Fatal error: %v\n", err)
		os.Exit(1)
	}
}
