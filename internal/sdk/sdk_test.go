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

func TestFlutterArchitecture(t *testing.T) {
	cases := map[string]string{"amd64": "x64", "arm64": "arm64"}
	for input, want := range cases {
		got, err := flutterArchitecture(input)
		if err != nil { t.Fatalf("%s: %v", input, err) }
		if got != want { t.Errorf("%s architecture = %q; want %q", input, got, want) }
	}
	if _, err := flutterArchitecture("386"); err == nil { t.Fatal("unsupported Flutter architecture accepted") }
}

func TestAndroidArchitecture(t *testing.T) {
	cases := map[string][2]string{
		"amd64": {"x86_64", "x86_64"},
		"arm64": {"arm64", "arm64-v8a"},
	}
	for input, want := range cases {
		cli, image, err := androidArchitecture(input)
		if err != nil { t.Fatalf("%s: %v", input, err) }
		if cli != want[0] || image != want[1] {
			t.Errorf("%s architecture = (%q, %q); want (%q, %q)", input, cli, image, want[0], want[1])
		}
	}
	if _, _, err := androidArchitecture("386"); err == nil { t.Fatal("unsupported Android architecture accepted") }
}

func TestConfigureAndroidRCPinsSDKAndDisablesMetrics(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	sdkDir := filepath.Join(home, "Android", "Sdk")
	if err := configureAndroidRC(sdkDir); err != nil { t.Fatal(err) }
	path := filepath.Join(home, ".androidrc")
	content, err := os.ReadFile(path)
	if err != nil { t.Fatal(err) }
	want := "--sdk=" + sdkDir + "\n--no-metrics\n"
	if string(content) != want { t.Fatalf("androidrc = %q; want %q", string(content), want) }
	info, err := os.Stat(path)
	if err != nil { t.Fatal(err) }
	if info.Mode().Perm() != 0o600 { t.Fatalf("androidrc mode = %o; want 600", info.Mode().Perm()) }
}
