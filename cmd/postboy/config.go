package main

import (
	"fmt"
	"os"

	"github.com/dheeraj080/PostBoy/internal/collection"
	"github.com/dheeraj080/PostBoy/internal/config"
	"github.com/dheeraj080/PostBoy/internal/validate"
)

// configCmd handles "postboy config <subcommand>".
func configCmd(args []string, dir string) int {
	if len(args) != 1 || args[0] != "validate" {
		fmt.Fprintln(os.Stderr, "usage: postboy config validate")
		return 2
	}
	return configValidateCmd(dir)
}

// configValidateCmd checks the raw on-disk config files before Normalize can
// repair them, so typos and invalid values are reported rather than hidden.
func configValidateCmd(dir string) int {
	cfg, err := config.LoadRaw(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "config: %v\n", err)
		return 1
	}
	cols, err := collection.LoadRaw(dir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "collections: %v\n", err)
		return 1
	}

	problems := validate.Config(cfg)
	problems = append(problems, validate.Collections(cols)...)
	if len(problems) > 0 {
		for _, p := range problems {
			fmt.Fprintf(os.Stderr, "  - %s\n", p)
		}
		fmt.Fprintf(os.Stderr, "%d problem(s) found\n", len(problems))
		return 1
	}
	fmt.Println("config.json and collections.json are valid")
	return 0
}
