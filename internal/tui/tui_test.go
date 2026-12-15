package tui

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/icrmahin/LNXForge/internal/apps"
	"github.com/icrmahin/LNXForge/internal/pkgmgr"
	"github.com/icrmahin/LNXForge/internal/system"
)

func TestBuildCurrentManifestCapturesWorkstationSelections(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)

	flutter := filepath.Join(home, ".local", "share", "lnxforge", "flutter", "current", "bin", "flutter")
	androidTools := filepath.Join(home, "Android", "Sdk", "platform-tools")
	if err := os.MkdirAll(filepath.Dir(flutter), 0o755); err != nil { t.Fatal(err) }
	if err := os.WriteFile(flutter, []byte("flutter"), 0o755); err != nil { t.Fatal(err) }
	if err := os.MkdirAll(androidTools, 0o755); err != nil { t.Fatal(err) }

	profiles := pkgmgr.Profiles()
	stackSelected := make([]bool, len(profiles))
	for i, item := range profiles { stackSelected[i] = item.ID == "javascript" }
	catalog := apps.Catalog()
	appSelected := make([]bool, len(catalog))
	for i, item := range catalog { appSelected[i] = item.ID == "org.mozilla.firefox" }

	manifest := buildCurrentManifest("dev-machine", profiles, stackSelected, catalog, appSelected, "whitesur", system.Info{Shell: "fish"})
	if manifest.Name != "dev-machine" { t.Fatalf("name = %q", manifest.Name) }
	if len(manifest.Stacks) != 1 || manifest.Stacks[0] != "javascript" { t.Fatalf("stacks = %#v", manifest.Stacks) }
	if len(manifest.Applications) != 1 || manifest.Applications[0] != "org.mozilla.firefox" { t.Fatalf("applications = %#v", manifest.Applications) }
	if manifest.Theme != "whitesur" || manifest.Shell != "fish" { t.Fatalf("theme/shell not captured: %#v", manifest) }
	if !manifest.Flutter || !manifest.Android { t.Fatalf("installed SDKs not captured: %#v", manifest) }
}
