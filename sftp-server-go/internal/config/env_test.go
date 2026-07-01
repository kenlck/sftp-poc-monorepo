package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ken/sftp-server-go/internal/config"
)

func TestLoad_passwordEnvSubstitution_resolvesFromEnvironment(t *testing.T) {
	t.Setenv("ALICE_PASSWORD", "from-env")

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(`
host_key:
  path: "`+filepath.Join(dir, "host_key")+`"
users:
  - username: alice
    password: "${ALICE_PASSWORD}"
    root_dir: "`+filepath.Join(dir, "alice")+`"
`), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.Users[0].Password != "from-env" {
		t.Errorf("Password = %q, want from-env", cfg.Users[0].Password)
	}
}

func TestLoad_missingEnvVarForPlaceholder_returnsError(t *testing.T) {
	t.Setenv("MISSING_PASSWORD", "")

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(`
host_key:
  path: "`+filepath.Join(dir, "host_key")+`"
users:
  - username: alice
    password: "${MISSING_PASSWORD}"
    root_dir: "`+filepath.Join(dir, "alice")+`"
`), 0644); err != nil {
		t.Fatal(err)
	}

	_, err := config.Load(path)
	if err == nil {
		t.Fatal("Load() expected error for missing env var")
	}
}

func TestLoad_sftpListenEnvOverridesConfigFile(t *testing.T) {
	t.Setenv("SFTP_LISTEN", ":7777")

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	if err := os.WriteFile(path, []byte(`
listen: ":2222"
host_key:
  path: "`+filepath.Join(dir, "host_key")+`"
users:
  - username: alice
    password: secret
    root_dir: "`+filepath.Join(dir, "alice")+`"
`), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Listen != ":7777" {
		t.Errorf("Listen = %q, want :7777", cfg.Listen)
	}
}

func TestLoad_userWithNoAuthMethods_returnsError(t *testing.T) {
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
		t.Fatal("Load() expected error for user with no auth methods")
	}
}
