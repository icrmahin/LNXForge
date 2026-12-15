package app

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveInstallPaths(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "lnxforge")
	if err := os.WriteFile(binary, []byte("binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(dir, "lnx")
	if err := os.Symlink("lnxforge", alias); err != nil {
		t.Fatal(err)
	}

	gotBinary, gotAlias, err := resolveInstallPaths(alias)
	if err != nil {
		t.Fatal(err)
	}
	if gotBinary != binary {
		t.Fatalf("binary path = %q, want %q", gotBinary, binary)
	}
	if gotAlias != alias {
		t.Fatalf("alias path = %q, want %q", gotAlias, alias)
	}
}

func TestRemoveInstallFilesRemovesOwnedAliasAndBinary(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "lnxforge")
	if err := os.WriteFile(binary, []byte("binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(dir, "lnx")
	if err := os.Symlink("lnxforge", alias); err != nil {
		t.Fatal(err)
	}

	if err := removeInstallFiles(binary, alias); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(binary); !os.IsNotExist(err) {
		t.Fatalf("expected binary to be removed, got err=%v", err)
	}
	if _, err := os.Lstat(alias); !os.IsNotExist(err) {
		t.Fatalf("expected alias to be removed, got err=%v", err)
	}
}

func TestRemoveInstallFilesPreservesUnrelatedAlias(t *testing.T) {
	dir := t.TempDir()
	binary := filepath.Join(dir, "lnxforge")
	if err := os.WriteFile(binary, []byte("binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(dir, "lnx")
	if err := os.WriteFile(alias, []byte("user file"), 0o644); err != nil {
		t.Fatal(err)
	}

	if err := removeInstallFiles(binary, alias); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(alias); err != nil {
		t.Fatalf("unrelated lnx path should be preserved: %v", err)
	}
}
