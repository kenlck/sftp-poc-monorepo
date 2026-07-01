package integration_test

import (
	"net"
	"testing"

	"golang.org/x/crypto/ssh"
)

func TestRSAHostKey_clientObservesRSAKeyType(t *testing.T) {
	addr, cleanup := startServerWithHostKeyAlgorithm(t, "rsa")
	defer cleanup()

	var observedType string
	config := &ssh.ClientConfig{
		User: "alice",
		Auth: []ssh.AuthMethod{
			ssh.Password("secret"),
		},
		HostKeyCallback: func(hostname string, remote net.Addr, key ssh.PublicKey) error {
			observedType = key.Type()
			return nil
		},
		Timeout: dialTimeout,
	}
	conn, err := ssh.Dial("tcp", addr, config)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()

	if observedType != "ssh-rsa" {
		t.Fatalf("host key type = %q, want ssh-rsa", observedType)
	}
}
