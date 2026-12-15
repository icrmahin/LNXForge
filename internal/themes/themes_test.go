package themes

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"github.com/icrmahin/LNXForge/internal/pkgmgr"
	"github.com/icrmahin/LNXForge/internal/system"
)

func TestValidateInstallChecksThemeDesktopAndPackageManager(t *testing.T) {
	gnome := system.Info{Desktop: "GNOME"}
	if err := ValidateInstall("yaru", gnome, pkgmgr.New("apt", "/usr/bin/apt-get")); err != nil {
		t.Fatalf("Yaru should be supported on GNOME with APT: %v", err)
	}
	if err := ValidateInstall("yaru", gnome, pkgmgr.New("zypper", "/usr/bin/zypper")); err == nil {
		t.Fatal("Yaru should not claim support for unverified Zypper package mappings")
	}
	if err := ValidateInstall("whitesur", system.Info{Desktop: "KDE Plasma"}, pkgmgr.New("apt", "/usr/bin/apt-get")); err == nil {
		t.Fatal("KDE Plasma should not be reported as a supported GTK theme adapter")
	}
	if err := ValidateInstall("unknown", gnome, pkgmgr.New("apt", "/usr/bin/apt-get")); err == nil {
		t.Fatal("unknown theme was accepted")
	}
}

func TestExtractZipPreservesInstallerPermission(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "theme.zip")
	file, err := os.Create(archivePath)
	if err != nil { t.Fatal(err) }
	writer := zip.NewWriter(file)
	header := &zip.FileHeader{Name: "Theme/install.sh"}
	header.SetMode(0o755)
	entry, err := writer.CreateHeader(header)
	if err != nil { t.Fatal(err) }
	if _, err := entry.Write([]byte("#!/bin/sh\nexit 0\n")); err != nil { t.Fatal(err) }
	if err := writer.Close(); err != nil { t.Fatal(err) }
	if err := file.Close(); err != nil { t.Fatal(err) }

	destination := filepath.Join(dir, "out")
	if err := extractZip(archivePath, destination); err != nil { t.Fatal(err) }
	info, err := os.Stat(filepath.Join(destination, "Theme", "install.sh"))
	if err != nil { t.Fatal(err) }
	if info.Mode().Perm()&0o111 == 0 { t.Fatal("installer executable bit was not preserved") }
}

func TestExtractZipRejectsPathTraversal(t *testing.T) {
	dir := t.TempDir()
	archivePath := filepath.Join(dir, "malicious.zip")
	file, err := os.Create(archivePath)
	if err != nil { t.Fatal(err) }
	writer := zip.NewWriter(file)
	entry, err := writer.Create("../escape.txt")
	if err != nil { t.Fatal(err) }
	if _, err := entry.Write([]byte("not safe")); err != nil { t.Fatal(err) }
	if err := writer.Close(); err != nil { t.Fatal(err) }
	if err := file.Close(); err != nil { t.Fatal(err) }

	destination := filepath.Join(dir, "out")
	if err := extractZip(archivePath, destination); err == nil { t.Fatal("path traversal archive was accepted") }
	if _, err := os.Stat(filepath.Join(dir, "escape.txt")); !os.IsNotExist(err) { t.Fatalf("archive wrote outside destination: %v", err) }
}
