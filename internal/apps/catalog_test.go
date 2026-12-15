package apps

import "testing"

func TestCatalogHasUniqueApplicationIDs(t *testing.T) {
	seen := map[string]bool{}
	for _, app := range Catalog() {
		if app.ID == "" { t.Fatal("catalog contains an empty application ID") }
		if seen[app.ID] { t.Fatalf("duplicate app ID %q", app.ID) }
		seen[app.ID] = true
		if app.Name == "" || app.Category == "" { t.Fatalf("incomplete catalog entry: %#v", app) }
	}
}

func TestValidateIDsRejectsUnlistedApplication(t *testing.T) {
	if _, err := validateIDs([]string{"org.mozilla.firefox"}); err != nil { t.Fatalf("known app was rejected: %v", err) }
	if _, err := validateIDs([]string{"org.example.malware"}); err == nil { t.Fatal("unlisted app was accepted") }
	if _, err := validateIDs(nil); err == nil { t.Fatal("empty application selection was accepted") }
}

func TestValidateIDsDeduplicates(t *testing.T) {
	ids, err := validateIDs([]string{"org.mozilla.firefox", "org.mozilla.firefox"})
	if err != nil { t.Fatal(err) }
	if len(ids) != 1 { t.Fatalf("expected one ID, got %#v", ids) }
}

func TestCatalogContainsCurrentAppIDs(t *testing.T) {
	required := []string{
		"org.mozilla.firefox",
		"com.brave.Browser",
		"org.chromium.Chromium",
		"com.google.Chrome",
		"com.vivaldi.Vivaldi",
		"com.visualstudio.code",
		"com.vscodium.codium",
		"dev.zed.Zed",
		"io.neovim.nvim",
		"com.sublimehq.SublimeText",
		"md.obsidian.Obsidian",
	}
	for _, id := range required {
		if _, ok := Find(id); !ok { t.Errorf("catalog is missing %q", id) }
	}
	if _, ok := Find("com.obsidian.Obsidian"); ok { t.Error("obsolete Obsidian application ID should not be present") }
	if _, ok := Find("com.sublimetext.three"); ok { t.Error("obsolete Sublime Text application ID should not be present") }
}

func TestValidateIDsExportedAPI(t *testing.T) {
	if err := ValidateIDs([]string{"org.mozilla.firefox", "com.vivaldi.Vivaldi"}); err != nil {
		t.Fatalf("valid IDs rejected: %v", err)
	}
	if err := ValidateIDs([]string{"org.example.unknown"}); err == nil {
		t.Fatal("unknown app ID accepted")
	}
}
