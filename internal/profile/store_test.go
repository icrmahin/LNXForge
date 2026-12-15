package profile

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func TestSaveLoadExportImportDelete(t *testing.T) {
	configRoot := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configRoot)

	manifest := Manifest{
		Name: "mahin-workstation",
		Stacks: []string{"expo", "javascript", "expo"},
		Applications: []string{"org.mozilla.firefox", "org.mozilla.firefox"},
		Theme: "yaru",
		Shell: "zsh",
		Flutter: true,
		Android: true,
	}
	if err := Save(manifest); err != nil { t.Fatal(err) }

	loaded, err := Load(manifest.Name)
	if err != nil { t.Fatal(err) }
	if loaded.SchemaVersion != SchemaVersion { t.Fatalf("schema = %d", loaded.SchemaVersion) }
	if !reflect.DeepEqual(loaded.Stacks, []string{"expo", "javascript"}) { t.Fatalf("stacks = %#v", loaded.Stacks) }
	if !reflect.DeepEqual(loaded.Applications, []string{"org.mozilla.firefox"}) { t.Fatalf("apps = %#v", loaded.Applications) }
	if loaded.Theme != "yaru" || loaded.Shell != "zsh" || !loaded.Flutter || !loaded.Android { t.Fatalf("profile fields were not preserved: %#v", loaded) }

	items, err := List()
	if err != nil { t.Fatal(err) }
	if len(items) != 1 || items[0].Name != manifest.Name { t.Fatalf("unexpected profiles: %#v", items) }

	exportPath := filepath.Join(t.TempDir(), "profile.json")
	if err := Export(manifest.Name, exportPath); err != nil { t.Fatal(err) }
	if err := Delete(manifest.Name); err != nil { t.Fatal(err) }
	if _, err := os.Stat(filepath.Join(configRoot, "lnxforge", "profiles", manifest.Name+".json")); !os.IsNotExist(err) { t.Fatalf("profile file still exists: %v", err) }
	if err := Import(exportPath); err != nil { t.Fatal(err) }
	if _, err := Load(manifest.Name); err != nil { t.Fatal(err) }
}

func TestSaveRejectsUnsafeNames(t *testing.T) {
	for _, name := range []string{"", ".", "..", "../outside", "profile/name", "profile name"} {
		if err := Save(Manifest{Name: name}); err == nil { t.Errorf("Save accepted unsafe name %q", name) }
	}
}

func TestImportDoesNotOverwriteExistingProfile(t *testing.T) {
	configRoot := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", configRoot)
	if err := Save(Manifest{Name: "existing", Stacks: []string{"javascript"}}); err != nil { t.Fatal(err) }
	source := filepath.Join(t.TempDir(), "import.json")
	data := []byte(`{"schema_version":1,"name":"existing","stacks":["python"]}`)
	if err := os.WriteFile(source, data, 0o600); err != nil { t.Fatal(err) }
	if err := Import(source); err == nil { t.Fatal("Import overwrote an existing profile") }
	loaded, err := Load("existing")
	if err != nil { t.Fatal(err) }
	if !reflect.DeepEqual(loaded.Stacks, []string{"javascript"}) { t.Fatalf("existing profile was modified: %#v", loaded.Stacks) }
}
