package logging_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/ken/sftp-server-go/internal/logging"
)

func TestLogger_startupIncludesListenAddressAndUserCount(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(false)
	logger.SetOutput(&buf)

	logger.Startup(":2222", 2)

	output := buf.String()
	if !strings.Contains(output, ":2222") {
		t.Fatalf("log = %q, want listen address", output)
	}
	if !strings.Contains(output, "2 user") {
		t.Fatalf("log = %q, want user count", output)
	}
}

func TestLogger_authFailureDoesNotIncludePassword(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(false)
	logger.SetOutput(&buf)

	logger.AuthFailure("alice", "invalid password")

	output := buf.String()
	if !strings.Contains(output, "auth failed") {
		t.Fatalf("log = %q, want auth failed", output)
	}
	if strings.Contains(output, "secret") {
		t.Fatalf("log must not contain password material")
	}
}

func TestLogger_debugModeLogsSFTPOperation(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(true)
	logger.SetOutput(&buf)

	logger.SFTP("alice", "READ", "docs/file.txt")

	output := buf.String()
	if !strings.Contains(output, "op=READ") || !strings.Contains(output, "docs/file.txt") {
		t.Fatalf("log = %q, want debug SFTP operation", output)
	}
}

func TestLogger_debugDisabledSkipsSFTPLogs(t *testing.T) {
	var buf bytes.Buffer
	logger := logging.New(false)
	logger.SetOutput(&buf)

	logger.SFTP("alice", "READ", "docs/file.txt")

	if buf.Len() != 0 {
		t.Fatalf("expected no debug output, got %q", buf.String())
	}
}
