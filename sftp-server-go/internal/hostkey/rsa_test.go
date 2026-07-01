package hostkey_test

import (
	"path/filepath"
	"testing"

	"github.com/ken/sftp-server-go/internal/hostkey"
)

func TestLoadOrGenerate_rsaAlgorithm_generatesAndReusesKey(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "host_key")

	signer1, err := hostkey.LoadOrGenerate(path, "rsa")
	if err != nil {
		t.Fatalf("LoadOrGenerate() error = %v", err)
	}
	if signer1.PublicKey().Type() != "ssh-rsa" {
		t.Fatalf("key type = %q, want ssh-rsa", signer1.PublicKey().Type())
	}

	signer2, err := hostkey.LoadOrGenerate(path, "rsa")
	if err != nil {
		t.Fatal(err)
	}
	if string(signer1.PublicKey().Marshal()) != string(signer2.PublicKey().Marshal()) {
		t.Fatal("second LoadOrGenerate() produced different RSA key material")
	}
}
