package integration_test

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"testing"

	pkgsftp "github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"
)

func TestPublicKeyAuth_matchingKeyCanListDirectory(t *testing.T) {
	signer := generateSigner(t)
	inline := string(ssh.MarshalAuthorizedKey(signer.PublicKey()))

	addr, cleanup := startServer(t, serverConfig{
		username:       "alice",
		authorizedKeys: []string{inline},
	})
	defer cleanup()

	client, sftpClient := connectWithKey(t, addr, "alice", signer)
	defer sftpClient.Close()
	defer client.Close()

	if _, err := sftpClient.ReadDir("."); err != nil {
		t.Fatalf("ReadDir() error = %v", err)
	}
}

func TestPublicKeyAuth_wrongKeyIsRejected(t *testing.T) {
	signer := generateSigner(t)
	wrong := generateSigner(t)
	inline := string(ssh.MarshalAuthorizedKey(signer.PublicKey()))

	addr, cleanup := startServer(t, serverConfig{
		username:       "alice",
		authorizedKeys: []string{inline},
	})
	defer cleanup()

	_, err := dialWithKey(addr, "alice", wrong)
	if err == nil {
		t.Fatal("expected authentication failure for wrong key")
	}
}

func TestEitherOrAuth_passwordWorksWhenKeysAlsoConfigured(t *testing.T) {
	signer := generateSigner(t)
	inline := string(ssh.MarshalAuthorizedKey(signer.PublicKey()))

	addr, cleanup := startServer(t, serverConfig{
		username:       "alice",
		password:       "secret",
		authorizedKeys: []string{inline},
	})
	defer cleanup()

	client, sftpClient := connectSFTP(t, addr, "alice", "secret")
	defer sftpClient.Close()
	defer client.Close()

	content := []byte("either-or")
	if err := writeFile(sftpClient, "either-or.txt", content); err != nil {
		t.Fatalf("writeFile() error = %v", err)
	}
	got, err := readFile(sftpClient, "either-or.txt")
	if err != nil {
		t.Fatalf("readFile() error = %v", err)
	}
	if !bytes.Equal(got, content) {
		t.Fatalf("content = %q, want %q", got, content)
	}
}

func TestKeyOnlyAuth_noPasswordRequired(t *testing.T) {
	signer := generateSigner(t)
	inline := string(ssh.MarshalAuthorizedKey(signer.PublicKey()))

	addr, cleanup := startServer(t, serverConfig{
		username:       "alice",
		authorizedKeys: []string{inline},
	})
	defer cleanup()

	client, sftpClient := connectWithKey(t, addr, "alice", signer)
	defer sftpClient.Close()
	defer client.Close()

	if err := writeFile(sftpClient, "key-only.txt", []byte("ok")); err != nil {
		t.Fatalf("writeFile() error = %v", err)
	}
}

func generateSigner(t *testing.T) ssh.Signer {
	t.Helper()
	_, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	return signer
}

func connectWithKey(t *testing.T, addr, user string, signer ssh.Signer) (*ssh.Client, *pkgsftp.Client) {
	t.Helper()
	client, err := dialWithKey(addr, user, signer)
	if err != nil {
		t.Fatalf("dialWithKey() error = %v", err)
	}
	sftpClient, err := pkgsftp.NewClient(client)
	if err != nil {
		client.Close()
		t.Fatalf("NewClient() error = %v", err)
	}
	return client, sftpClient
}

func dialWithKey(addr, user string, signer ssh.Signer) (*ssh.Client, error) {
	config := &ssh.ClientConfig{
		User: user,
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(signer),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         dialTimeout,
	}
	return ssh.Dial("tcp", addr, config)
}
