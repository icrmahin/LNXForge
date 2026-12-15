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
