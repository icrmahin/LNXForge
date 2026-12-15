package themes

import (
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
