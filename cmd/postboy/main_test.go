package main

import (
	"strings"
	"testing"
)

func TestParseGlobalFlags(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		dir     string
		demo    bool
		version bool
		rest    []string
		wantErr bool
	}{
		{name: "no args"},
		{
			name: "dir before subcommand",
			args: []string{"--data-dir", "/tmp/pb", "run", "coll"},
			dir:  "/tmp/pb",
			rest: []string{"run", "coll"},
		},
		{
			name: "dir after subcommand",
			args: []string{"run", "--data-dir=/tmp/pb", "--verbose", "coll"},
			dir:  "/tmp/pb",
			rest: []string{"run", "--verbose", "coll"},
		},
		{
			name:    "version anywhere",
			args:    []string{"run", "--version"},
			version: true,
			rest:    []string{"run"},
		},
		{
			name: "demo",
			args: []string{"--demo"},
			demo: true,
		},
		{
			name: "double dash stops global parsing",
			args: []string{"--data-dir", "/tmp/pb", "--", "--version"},
			dir:  "/tmp/pb",
			rest: []string{"--version"},
		},
		{
			name:    "missing dir value",
			args:    []string{"--data-dir"},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			g, err := parseGlobalFlags(tt.args)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if g.dataDir != tt.dir || g.demo != tt.demo || g.version != tt.version {
				t.Fatalf("got dir=%q demo=%v version=%v", g.dataDir, g.demo, g.version)
			}
			if got := strings.Join(g.rest, "|"); got != strings.Join(tt.rest, "|") {
				t.Fatalf("rest=%q want %q", got, strings.Join(tt.rest, "|"))
			}
		})
	}
}

func TestCompletionScripts(t *testing.T) {
	for _, shell := range []string{"bash", "zsh", "fish", "powershell"} {
		script, ok := completionScripts[shell]
		if !ok || !strings.Contains(script, "postboy") {
			t.Fatalf("missing or empty completion script for %s", shell)
		}
	}
	if err := printCompletion([]string{"tcsh"}); err == nil {
		t.Fatal("expected an error for an unsupported shell")
	}
	if err := printCompletion(nil); err == nil {
		t.Fatal("expected an error when no shell is given")
	}
}
