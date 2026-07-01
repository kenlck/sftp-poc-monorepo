package integration_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ken/sftp-server-go/internal/logging"
)

func TestLogging_successfulConnectionIsLogged(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(false)
	logger.SetOutput(&buf)

	addr, cleanup := startServer(t, serverConfig{
		username: "alice",
		password: "secret",
		logger:   logger,
	})
	defer cleanup()

	client, sftpClient := connectSFTP(t, addr, "alice", "secret")
	defer sftpClient.Close()
	defer client.Close()

	if _, err := sftpClient.ReadDir("."); err != nil {
		t.Fatal(err)
	}

	output := buf.String()
	if !strings.Contains(output, `connect user="alice"`) {
		t.Fatalf("log = %q, want connect event", output)
	}
}

func TestLogging_failedAuthenticationIsLogged(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(false)
	logger.SetOutput(&buf)

	addr, cleanup := startServer(t, serverConfig{
		username: "alice",
		password: "secret",
		logger:   logger,
	})
	defer cleanup()

	_, err := dialSSH(addr, "alice", "wrong")
	if err == nil {
		t.Fatal("expected auth failure")
	}

	output := buf.String()
	if !strings.Contains(output, "auth failed") {
		t.Fatalf("log = %q, want auth failure", output)
	}
	if strings.Contains(output, "wrong") {
		t.Fatalf("log must not contain attempted password")
	}
}

func TestLogging_debugModeLogsSFTPRead(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(true)
	logger.SetOutput(&buf)

	addr, cleanup := startServer(t, serverConfig{
		username: "alice",
		password: "secret",
		logger:   logger,
	})
	defer cleanup()

	client, sftpClient := connectSFTP(t, addr, "alice", "secret")
	defer sftpClient.Close()
	defer client.Close()

	if err := writeFile(sftpClient, "trace.txt", []byte("x")); err != nil {
		t.Fatal(err)
	}

	output := buf.String()
	if !strings.Contains(output, "op=WRITE") || !strings.Contains(output, "trace.txt") {
		t.Fatalf("log = %q, want debug SFTP operation", output)
	}
}
