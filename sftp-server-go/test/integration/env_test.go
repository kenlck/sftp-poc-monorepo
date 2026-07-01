package integration_test

import (
	"testing"
)

func TestEnvResolvedPassword_allowsSFTPConnect(t *testing.T) {
	t.Setenv("INTEGRATION_PASSWORD", "env-secret")

	addr, cleanup := startServer(t, serverConfig{
		username: "alice",
		password: "${INTEGRATION_PASSWORD}",
	})
	defer cleanup()

	client, sftpClient := connectSFTP(t, addr, "alice", "env-secret")
	defer sftpClient.Close()
	defer client.Close()

	if _, err := sftpClient.ReadDir("."); err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
}
