package server_test

import (
	"strings"
	"testing"

	"github.com/ken/sftp-server-go/internal/server"
)

func TestResolveRootPath_rejectsTraversal(t *testing.T) {
	root := t.TempDir()

	_, err := server.ResolveRootPathForTest(root, "../etc/passwd")
	if err == nil {
		t.Fatal("expected error for ../ traversal")
	}
	if !strings.Contains(err.Error(), "escapes root") {
		t.Fatalf("error = %v, want escape message", err)
	}
}

func TestResolveRootPath_allowsRelativePaths(t *testing.T) {
	root := t.TempDir()

	path, err := server.ResolveRootPathForTest(root, "docs/file.txt")
	if err != nil {
		t.Fatalf("ResolveRootPathForTest() error = %v", err)
	}
	if !strings.HasSuffix(path, "docs/file.txt") {
		t.Fatalf("path = %q, want suffix docs/file.txt", path)
	}
}
