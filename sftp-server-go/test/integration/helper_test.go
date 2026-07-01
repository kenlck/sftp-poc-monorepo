package integration_test

import (
	"fmt"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/ken/sftp-server-go/internal/config"
	"github.com/ken/sftp-server-go/internal/logging"
	"github.com/ken/sftp-server-go/internal/server"
)

const dialTimeout = 5 * time.Second

type serverConfig struct {
	username       string
	password       string
	authorizedKeys []string
	logger         *logging.Logger
}

func startServer(t *testing.T, cfg serverConfig) (addr string, cleanup func()) {
	t.Helper()

	dir := t.TempDir()
	root := filepath.Join(dir, cfg.username)
	hostKeyPath := filepath.Join(dir, "host_key")
	configPath := filepath.Join(dir, "config.yaml")

	var userYAML strings.Builder
	fmt.Fprintf(&userYAML, "  - username: %s\n", cfg.username)
	fmt.Fprintf(&userYAML, "    root_dir: %q\n", root)
	if cfg.password != "" {
		fmt.Fprintf(&userYAML, "    password: %q\n", cfg.password)
	}
	if len(cfg.authorizedKeys) > 0 {
		userYAML.WriteString("    authorized_keys:\n")
		for _, key := range cfg.authorizedKeys {
			fmt.Fprintf(&userYAML, "      - %q\n", key)
		}
	}

	configBody := fmt.Sprintf(`
listen: "127.0.0.1:0"
host_key:
  path: %q
  algorithm: ed25519
users:
%s`, hostKeyPath, userYAML.String())

	if err := os.WriteFile(configPath, []byte(configBody), 0644); err != nil {
		t.Fatal(err)
	}

	loaded, err := config.Load(configPath)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	srv, err := server.New(loaded, cfg.logger)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	go func() {
		_ = srv.Serve(ln)
	}()

	return ln.Addr().String(), func() {
		_ = srv.Close()
		_ = ln.Close()
	}
}

func startServerWithHostKeyAlgorithm(t *testing.T, algorithm string) (addr string, cleanup func()) {
	t.Helper()

	dir := t.TempDir()
	hostKeyPath := filepath.Join(dir, "host_key")
	configPath := filepath.Join(dir, "config.yaml")
	root := filepath.Join(dir, "alice")

	configBody := fmt.Sprintf(`
listen: "127.0.0.1:0"
host_key:
  path: %q
  algorithm: %q
users:
  - username: alice
    password: secret
    root_dir: %q
`, hostKeyPath, algorithm, root)

	if err := os.WriteFile(configPath, []byte(configBody), 0644); err != nil {
		t.Fatal(err)
	}

	loaded, err := config.Load(configPath)
	if err != nil {
		t.Fatal(err)
	}

	srv, err := server.New(loaded, nil)
	if err != nil {
		t.Fatal(err)
	}

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	go func() {
		_ = srv.Serve(ln)
	}()

	return ln.Addr().String(), func() {
		_ = srv.Close()
		_ = ln.Close()
	}
}
