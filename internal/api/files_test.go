package api

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSafePath(t *testing.T) {
	root := t.TempDir()
	if err := os.MkdirAll(filepath.Join(root, "world"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := safePath(root, "world/level.dat"); err != nil {
		t.Fatalf("normal path failed: %v", err)
	}
	if _, _, err := safePath(root, "../secret"); err == nil {
		t.Fatal("expected traversal to fail")
	}
	if _, _, err := safePath(root, "/etc/passwd"); err == nil {
		t.Fatal("expected absolute path to fail")
	}
}

func TestSafePathSymlink(t *testing.T) {
	root := t.TempDir()
	outside := t.TempDir()
	if err := os.Symlink(outside, filepath.Join(root, "escape")); err != nil {
		t.Skip("symlink not supported")
	}
	if _, _, err := safePath(root, "escape/file"); err == nil {
		t.Fatal("expected symlink escape to fail")
	}
}
