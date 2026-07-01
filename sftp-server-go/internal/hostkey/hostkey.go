package hostkey

import (
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/rsa"
	"encoding/pem"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/crypto/ssh"
)

func LoadOrGenerate(path, algorithm string) (ssh.Signer, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return nil, fmt.Errorf("create host key directory: %w", err)
	}

	if data, err := os.ReadFile(path); err == nil {
		return ssh.ParsePrivateKey(data)
	} else if !os.IsNotExist(err) {
		return nil, fmt.Errorf("read host key: %w", err)
	}

	signer, pem, err := generate(algorithm)
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(path, pem, 0600); err != nil {
		return nil, fmt.Errorf("write host key: %w", err)
	}
	return signer, nil
}

func generate(algorithm string) (ssh.Signer, []byte, error) {
	switch algorithm {
	case "ed25519", "":
		_, priv, err := ed25519.GenerateKey(rand.Reader)
		if err != nil {
			return nil, nil, fmt.Errorf("generate ed25519 key: %w", err)
		}
		signer, err := ssh.NewSignerFromKey(priv)
		if err != nil {
			return nil, nil, fmt.Errorf("create ed25519 signer: %w", err)
		}
		pemBlock, err := ssh.MarshalPrivateKey(priv, "")
		if err != nil {
			return nil, nil, fmt.Errorf("marshal ed25519 key: %w", err)
		}
		pem, err := encodePEM(pemBlock)
		if err != nil {
			return nil, nil, err
		}
		return signer, pem, nil
	case "rsa":
		key, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			return nil, nil, fmt.Errorf("generate rsa key: %w", err)
		}
		signer, err := ssh.NewSignerFromKey(key)
		if err != nil {
			return nil, nil, fmt.Errorf("create rsa signer: %w", err)
		}
		pemBlock, err := ssh.MarshalPrivateKey(key, "")
		if err != nil {
			return nil, nil, fmt.Errorf("marshal rsa key: %w", err)
		}
		pem, err := encodePEM(pemBlock)
		if err != nil {
			return nil, nil, err
		}
		return signer, pem, nil
	default:
		return nil, nil, fmt.Errorf("unsupported host key algorithm %q", algorithm)
	}
}

func encodePEM(block *pem.Block) ([]byte, error) {
	var buf bytes.Buffer
	if err := pem.Encode(&buf, block); err != nil {
		return nil, fmt.Errorf("encode pem: %w", err)
	}
	return buf.Bytes(), nil
}
