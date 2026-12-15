package system

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadOSRelease(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "os-release")
	content := "# test\nNAME=Fedora Linux\nPRETTY_NAME=\"Fedora Linux 45 (Workstation Edition)\"\nID=fedora\nID_LIKE=\"rhel centos\"\nVERSION_ID='45'\n"
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil { t.Fatal(err) }
	values := readOSRelease(path)
	if values["PRETTY_NAME"] != "Fedora Linux 45 (Workstation Edition)" { t.Fatalf("unexpected pretty name: %q", values["PRETTY_NAME"]) }
	if values["ID_LIKE"] != "rhel centos" { t.Fatalf("unexpected ID_LIKE: %q", values["ID_LIKE"]) }
	if values["VERSION_ID"] != "45" { t.Fatalf("unexpected VERSION_ID: %q", values["VERSION_ID"]) }
}

func TestNormalizeDesktop(t *testing.T) {
	cases := map[string]string{
		"GNOME": "GNOME", "KDE:Plasma": "KDE Plasma", "XFCE": "XFCE",
		"X-Cinnamon": "Cinnamon", "MATE": "MATE", "Hyprland": "Hyprland", "": "Unknown / TTY",
	}
	for input, expected := range cases {
		if actual := normalizeDesktop(input); actual != expected { t.Errorf("normalizeDesktop(%q) = %q; want %q", input, actual, expected) }
	}
}

func TestShellName(t *testing.T) {
	if got := shellName("/usr/bin/zsh"); got != "zsh" { t.Fatalf("got %q, want zsh", got) }
}
