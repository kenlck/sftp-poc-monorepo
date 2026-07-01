package hostkey_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/ken/sftp-server-go/internal/hostkey"
)

func TestLoadOrGenerate_createsKeyOnFirstRun(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "host_key")

	signer1, err := hostkey.LoadOrGenerate(path, "ed25519")
	if err != nil {
		t.Fatalf("LoadOrGenerate() error = %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("host key file not created: %v", err)
	}

	signer2, err := hostkey.LoadOrGenerate(path, "ed25519")
	if err != nil {
		t.Fatalf("LoadOrGenerate() second call error = %v", err)
	}

	if signer1.PublicKey().Type() != "ssh-ed25519" {
		t.Errorf("key type = %q, want ssh-ed25519", signer1.PublicKey().Type())
	}
	if string(signer1.PublicKey().Marshal()) != string(signer2.PublicKey().Marshal()) {
		t.Error("second LoadOrGenerate() produced different key material")
	}
}
