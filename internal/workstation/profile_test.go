package workstation

import (
	"testing"

	"github.com/icrmahin/LNXForge/internal/pkgmgr"
	"github.com/icrmahin/LNXForge/internal/profile"
	"github.com/icrmahin/LNXForge/internal/system"
)

func TestPrepareProfileBuildsCrossDistroPlan(t *testing.T) {
	manifest := profile.Manifest{
		Name: "frontend",
		Stacks: []string{"javascript", "nextjs"},
		Applications: []string{"org.mozilla.firefox"},
	}
	plan, err := PrepareProfile(manifest, pkgmgr.New("dnf", "/usr/bin/dnf"), system.Info{Desktop: "KDE Plasma"})
	if err != nil { t.Fatalf("valid profile rejected: %v", err) }
	if len(plan.Packages.Packages) == 0 { t.Fatal("expected package plan") }
	if len(plan.Applications) != 1 || plan.Applications[0] != "org.mozilla.firefox" { t.Fatalf("unexpected application plan: %#v", plan.Applications) }
}

func TestPrepareProfileRejectsUnknownStackBeforeChanges(t *testing.T) {
	_, err := PrepareProfile(profile.Manifest{Stacks: []string{"made-up"}}, pkgmgr.New("dnf", "/usr/bin/dnf"), system.Info{Desktop: "GNOME"})
	if err == nil { t.Fatal("unknown stack was accepted") }
}

func TestPrepareProfileRejectsUnknownApplicationBeforeChanges(t *testing.T) {
	_, err := PrepareProfile(profile.Manifest{Applications: []string{"org.example.not-in-catalog"}}, pkgmgr.New("dnf", "/usr/bin/dnf"), system.Info{Desktop: "GNOME"})
	if err == nil { t.Fatal("unknown application was accepted") }
}

func TestPrepareProfileRejectsUnsupportedThemeBeforeChanges(t *testing.T) {
	_, err := PrepareProfile(profile.Manifest{Theme: "yaru"}, pkgmgr.New("zypper", "/usr/bin/zypper"), system.Info{Desktop: "GNOME"})
	if err == nil { t.Fatal("unsupported Yaru package mapping was accepted") }
}

func TestPrepareProfileRejectsUnsupportedShellPreference(t *testing.T) {
	_, err := PrepareProfile(profile.Manifest{Shell: "nushell"}, pkgmgr.New("dnf", "/usr/bin/dnf"), system.Info{Desktop: "GNOME"})
	if err == nil { t.Fatal("unsupported shell preference was accepted") }
}

func TestPrepareProfileKeepsShellPreferenceNonDestructive(t *testing.T) {
	plan, err := PrepareProfile(profile.Manifest{Shell: "fish"}, pkgmgr.New("dnf", "/usr/bin/dnf"), system.Info{Desktop: "GNOME"})
	if err != nil { t.Fatal(err) }
	if plan.Shell != "fish" { t.Fatalf("shell preference = %q; want fish", plan.Shell) }
	if len(plan.Notes) == 0 { t.Fatal("expected note that profile does not switch the login shell") }
}
