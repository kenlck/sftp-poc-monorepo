package integration_test

import (
	"os"
	"testing"
)

func TestChrootOperations_mkdirRenameRemoveStat(t *testing.T) {
	addr, cleanup := startServer(t, serverConfig{
		username: "alice",
		password: "secret",
	})
	defer cleanup()

	_, sftpClient := connectSFTP(t, addr, "alice", "secret")
	defer sftpClient.Close()

	if err := sftpClient.Mkdir("docs"); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}

	if err := writeFile(sftpClient, "docs/note.txt", []byte("rename-me")); err != nil {
		t.Fatalf("writeFile() error = %v", err)
	}

	info, err := sftpClient.Stat("docs/note.txt")
	if err != nil {
		t.Fatalf("Stat() error = %v", err)
	}
	if info.Size() != 9 {
		t.Fatalf("Stat() size = %d, want 9", info.Size())
	}

	if err := sftpClient.Rename("docs/note.txt", "docs/renamed.txt"); err != nil {
		t.Fatalf("Rename() error = %v", err)
	}

	if err := sftpClient.Remove("docs/renamed.txt"); err != nil {
		t.Fatalf("Remove() error = %v", err)
	}

	if err := sftpClient.RemoveDirectory("docs"); err != nil {
		t.Fatalf("RemoveDirectory() error = %v", err)
	}
}

func TestChrootOperations_pathTraversalIsRejected(t *testing.T) {
	addr, cleanup := startServer(t, serverConfig{
		username: "alice",
		password: "secret",
	})
	defer cleanup()

	_, sftpClient := connectSFTP(t, addr, "alice", "secret")
	defer sftpClient.Close()

	if err := sftpClient.Mkdir("docs"); err != nil {
		t.Fatalf("Mkdir() error = %v", err)
	}
	if _, err := sftpClient.Stat("../../etc/passwd"); err == nil {
		t.Fatal("Stat outside root expected error")
	}
	if _, err := sftpClient.ReadDir("docs/../../../etc"); err == nil {
		t.Fatal("ReadDir with traversal expected error")
	}
}

func TestChrootOperations_outsideRootFileCannotBeRead(t *testing.T) {
	addr, cleanup := startServer(t, serverConfig{
		username: "alice",
		password: "secret",
	})
	defer cleanup()

	dir := t.TempDir()
	outside := dir + "/outside.txt"
	if err := os.WriteFile(outside, []byte("secret"), 0644); err != nil {
		t.Fatal(err)
	}

	_, sftpClient := connectSFTP(t, addr, "alice", "secret")
	defer sftpClient.Close()

	if _, err := sftpClient.Open("../outside.txt"); err == nil {
		t.Fatal("Open outside root expected error")
	}
}
