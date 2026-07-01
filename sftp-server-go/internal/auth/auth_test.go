package auth_test

import (
	"crypto/ed25519"
	"crypto/rand"
	"os"
	"path/filepath"
	"testing"

	"github.com/ken/sftp-server-go/internal/auth"
	"github.com/ken/sftp-server-go/internal/config"
	"golang.org/x/crypto/ssh"
)

func TestNew_inlineAuthorizedKey_authenticatesMatchingPublicKey(t *testing.T) {
	signer := generateSigner(t)
	inline := string(ssh.MarshalAuthorizedKey(signer.PublicKey()))

	cfg := &config.Config{
		HostKey: config.HostKey{Path: t.TempDir() + "/host_key"},
		Users: []config.User{{
			Username:       "alice",
			RootDir:        t.TempDir(),
			AuthorizedKeys: []string{inline},
		}},
	}

	authenticator, err := auth.New(cfg)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if !authenticator.PublicKey("alice", signer.PublicKey()) {
		t.Fatal("PublicKey() = false, want true for matching key")
	}
}

func TestNew_authorizedKeyFile_authenticatesMatchingPublicKey(t *testing.T) {
	signer := generateSigner(t)
	keyPath := filepath.Join(t.TempDir(), "alice.pub")
	if err := os.WriteFile(keyPath, ssh.MarshalAuthorizedKey(signer.PublicKey()), 0644); err != nil {
		t.Fatal(err)
	}

	cfg := &config.Config{
		HostKey: config.HostKey{Path: t.TempDir() + "/host_key"},
		Users: []config.User{{
			Username:       "alice",
			RootDir:        t.TempDir(),
			AuthorizedKeys: []string{keyPath},
		}},
	}

	authenticator, err := auth.New(cfg)
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	if !authenticator.PublicKey("alice", signer.PublicKey()) {
		t.Fatal("PublicKey() = false, want true for key loaded from file")
	}
}

func TestPublicKey_wrongKeyIsRejected(t *testing.T) {
	signer := generateSigner(t)
	other := generateSigner(t)
	inline := string(ssh.MarshalAuthorizedKey(signer.PublicKey()))

	cfg := &config.Config{
		HostKey: config.HostKey{Path: t.TempDir() + "/host_key"},
		Users: []config.User{{
			Username:       "alice",
			RootDir:        t.TempDir(),
			AuthorizedKeys: []string{inline},
		}},
	}

	authenticator, err := auth.New(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if authenticator.PublicKey("alice", other.PublicKey()) {
		t.Fatal("PublicKey() = true, want false for non-matching key")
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
