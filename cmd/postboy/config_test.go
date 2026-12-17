package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/dheeraj080/PostBoy/internal/collection"
	"github.com/dheeraj080/PostBoy/internal/config"
)

func TestConfigValidateCmd(t *testing.T) {
	dir := t.TempDir()
	if code := configValidateCmd(dir); code != 0 {
		t.Fatalf("empty dir: code = %d", code)
	}

	bad := `{"version":2,"environments":[{"name":"","vars":{"bad-name":"x"}}],"secret_names":["also-bad"],"timeout_seconds":-1}`
	if err := os.WriteFile(filepath.Join(dir, config.FileName), []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := configValidateCmd(dir); code != 1 {
		t.Fatalf("bad config: code = %d", code)
	}
}

func TestConfigValidateCmdCollections(t *testing.T) {
	dir := t.TempDir()
	bad := `{"version":1,"collections":[{"name":"","requests":[{"method":"","url":"","assertions":[{"type":"cookie"}]}]}]}`
	if err := os.WriteFile(filepath.Join(dir, collection.FileName), []byte(bad), 0o600); err != nil {
		t.Fatal(err)
	}
	if code := configValidateCmd(dir); code != 1 {
		t.Fatalf("bad collections: code = %d", code)
	}
}

func TestConfigCmdUsage(t *testing.T) {
	if code := configCmd(nil, t.TempDir()); code != 2 {
		t.Fatalf("no args: code = %d", code)
	}
	if code := configCmd([]string{"check"}, t.TempDir()); code != 2 {
		t.Fatalf("unknown subcommand: code = %d", code)
	}
}
