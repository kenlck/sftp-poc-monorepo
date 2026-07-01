package integration_test

import (
	"bytes"
	"io"
	"testing"

	pkgsftp "github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

func TestPasswordAuth_SFTPListUploadDownload(t *testing.T) {
	addr, cleanup := startServer(t, serverConfig{
		username: "alice",
		password: "secret",
	})
	defer cleanup()

	client, sftpClient := connectSFTP(t, addr, "alice", "secret")
	defer sftpClient.Close()
	defer client.Close()

	entries, err := sftpClient.ReadDir(".")
	if err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
	if len(entries) != 0 {
		t.Fatalf("ReadDir() count = %d, want 0", len(entries))
	}

	content := []byte("hello sftp")
	if err := writeFile(sftpClient, "greeting.txt", content); err != nil {
		t.Fatalf("writeFile() error = %v", err)
	}

	got, err := readFile(sftpClient, "greeting.txt")
	if err != nil {
		t.Fatalf("readFile() error = %v", err)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("download content = %q, want %q", got, content)
	}
}

func TestPasswordAuth_unknownUserIsRejected(t *testing.T) {
	addr, cleanup := startServer(t, serverConfig{
		username: "alice",
		password: "secret",
	})
	defer cleanup()

	_, err := dialSSH(addr, "bob", "secret")
	if err == nil {
		t.Fatal("expected authentication failure for unknown user")
	}
}

func connectSFTP(t *testing.T, addr, user, password string) (*ssh.Client, *pkgsftp.Client) {
	t.Helper()
	client, err := dialSSH(addr, user, password)
	if err != nil {
		t.Fatalf("dialSSH() error = %v", err)
	}
	sftpClient, err := pkgsftp.NewClient(client)
	if err != nil {
		client.Close()
		t.Fatalf("NewClient() error = %v", err)
	}
	return client, sftpClient
}

func dialSSH(addr, user, password string) (*ssh.Client, error) {
	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.Password(password),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         dialTimeout,
	}
	return ssh.Dial("tcp", addr, config)
}

func writeFile(client *pkgsftp.Client, name string, content []byte) error {
	f, err := client.Create(name)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.Write(content)
	return err
}

func readFile(client *pkgsftp.Client, name string) ([]byte, error) {
	f, err := client.Open(name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(f)
}
