package sdk

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

func TestVerifySHA256(t *testing.T) {
	path := filepath.Join(t.TempDir(), "archive")
	data := []byte("lnxforge-test-archive")
	if err := os.WriteFile(path, data, 0o600); err != nil { t.Fatal(err) }
	sum := sha256.Sum256(data)
	if err := verifySHA256(path, hex.EncodeToString(sum[:])); err != nil { t.Fatalf("valid checksum failed: %v", err) }
	if err := verifySHA256(path, "0000000000000000000000000000000000000000000000000000000000000000"); err == nil { t.Fatal("invalid checksum was accepted") }
}

func TestUpsertMarkedBlockIsIdempotent(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".bashrc")
	if err := os.WriteFile(path, []byte("export PATH=/usr/bin:$PATH\n"), 0o600); err != nil { t.Fatal(err) }
	start, end := "# >>> LNXForge >>>", "# <<< LNXForge <<<"
	block := start + "\nexport TEST_LNXFORGE=1\n" + end + "\n"
	if err := upsertMarkedBlock(path, start, end, block); err != nil { t.Fatal(err) }
	if err := upsertMarkedBlock(path, start, end, block); err != nil { t.Fatal(err) }
	content, err := os.ReadFile(path)
	if err != nil { t.Fatal(err) }
	text := string(content)
	if count := len([]byte(text)) - len([]byte(removeAll(text, block))); count != len([]byte(block)) {
		t.Fatalf("managed block was duplicated: %q", text)
	}
	if !containsText(text, "export PATH=/usr/bin:$PATH") { t.Fatal("existing shell configuration was lost") }
}

func removeAll(value, target string) string {
	for {
		next := replaceOnce(value, target)
		if next == value { return value }
		value = next
	}
}

func replaceOnce(value, target string) string {
	index := -1
	for i := 0; i+len(target) <= len(value); i++ {
		if value[i:i+len(target)] == target { index = i; break }
	}
	if index < 0 { return value }
	return value[:index] + value[index+len(target):]
}

func containsText(value, target string) bool {
	for i := 0; i+len(target) <= len(value); i++ {
		if value[i:i+len(target)] == target { return true }
	}
	return false
}
