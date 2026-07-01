package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ken/sftp-server-go/internal/config"
)

func TestLoad_validConfigFile_returnsListenAddressAndUser(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(`
listen: ":9999"
host_key:
  path: "`+filepath.Join(dir, "host_key")+`"
  algorithm: ed25519
users:
  - username: alice
    password: secret
    root_dir: "`+filepath.Join(dir, "alice")+`"
`), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Listen != ":9999" {
		t.Errorf("Listen = %q, want :9999", cfg.Listen)
	}
	if len(cfg.Users) != 1 {
		t.Fatalf("Users count = %d, want 1", len(cfg.Users))
	}
	if cfg.Users[0].Username != "alice" {
		t.Errorf("Username = %q, want alice", cfg.Users[0].Username)
	}
	if cfg.Users[0].Password != "secret" {
		t.Errorf("Password = %q, want secret", cfg.Users[0].Password)
	}
}

func TestLoad_missingUserFields_returnsError(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(`
host_key:
  path: "`+filepath.Join(dir, "host_key")+`"
users:
  - username: alice
    root_dir: "`+filepath.Join(dir, "alice")+`"
`), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := config.Load(path)
	if err == nil {
		t.Fatal("Load() expected error for missing password, got nil")
	}
}
