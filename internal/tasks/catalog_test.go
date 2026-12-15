package tasks

import (
	"reflect"
	"testing"

	"github.com/icrmahin/LNXForge/internal/system"
)

func TestCatalogIncludesFiveLinutilStyleCategories(t *testing.T) {
	items := Catalog("apt", system.Info{Desktop: "GNOME"})
	seen := map[string]bool{}
	for _, item := range items {
		seen[item.Category] = true
	}
	for _, category := range []string{"Applications Setup", "Gaming", "Security", "System Setup", "Utilities"} {
		if !seen[category] {
			t.Errorf("missing category %q", category)
		}
	}
}

func TestCatalogIncludesGamingAndSecurityFeatures(t *testing.T) {
	items := Catalog("apt", system.Info{})
	required := []string{"app:com.valvesoftware.Steam", "app:net.lutris.Lutris", "security:network", "security:firewall-baseline", "system:fstrim", "utility:wifi-status"}
	found := map[string]bool{}
	for _, item := range items {
		found[item.ID] = true
	}
	for _, id := range required {
		if !found[id] {
			t.Errorf("catalog missing task %q", id)
		}
	}
}

func TestSearchMatchesNameCategoryAndDescription(t *testing.T) {
	items := Catalog("apt", system.Info{})
	for _, query := range []string{"Steam", "utilities", "rootkit"} {
		if got := Search(items, query); len(got) == 0 {
			t.Errorf("search %q returned no items", query)
		}
	}
}

func TestBuildPlanDeduplicatesPackagesAndApplications(t *testing.T) {
	items := Catalog("apt", system.Info{})
	plan, err := BuildPlan(items, []string{"stack:essentials", "stack:javascript", "app:com.valvesoftware.Steam", "app:com.valvesoftware.Steam"}, "apt")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(plan.Applications, []string{"com.valvesoftware.Steam"}) {
		t.Fatalf("applications = %#v", plan.Applications)
	}
	if !contains(plan.Packages, "git") || !contains(plan.Packages, "nodejs") {
		t.Fatalf("package plan is missing expected packages: %#v", plan.Packages)
	}
}

func TestBuildPlanRejectsUnknownID(t *testing.T) {
	items := Catalog("apt", system.Info{})
	if _, err := BuildPlan(items, []string{"task:not-listed"}, "apt"); err == nil {
		t.Fatal("unknown task ID should be rejected")
	}
}

func TestRiskyActionsCannotBeMultiSelected(t *testing.T) {
	items := Catalog("apt", system.Info{})
	for _, id := range []string{"security:firewall-baseline", "system:update", "system:cleanup", "system:zram"} {
		item, ok := Find(items, id)
		if !ok {
			t.Fatalf("missing task %q", id)
		}
		if item.MultiSelect {
			t.Errorf("risky action %q must not be multi-selectable", id)
		}
	}
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func TestAutomationRejectsHighImpactTasks(t *testing.T) {
	items := Catalog("apt", system.Info{})
	for _, id := range []string{"security:firewall-baseline", "system:update", "system:cleanup", "system:zram", "system:fstrim", "utility:printer", "system:virtualization"} {
		plan, err := BuildPlan(items, []string{id}, "apt")
		if err != nil {
			t.Fatal(err)
		}
		if err := ValidateAutomation(plan); err == nil {
			t.Errorf("task %q should not bypass confirmation", id)
		}
	}
}

func TestAutomationAllowsReviewedInstallAndReadOnlyTasks(t *testing.T) {
	items := Catalog("apt", system.Info{})
	for _, id := range []string{"app:com.valvesoftware.Steam", "gaming:runtime", "security:firewall-status", "utility:wifi-status"} {
		plan, err := BuildPlan(items, []string{id}, "apt")
		if err != nil {
			t.Fatal(err)
		}
		if err := ValidateAutomation(plan); err != nil {
			t.Errorf("task %q should be automation-safe: %v", id, err)
		}
	}
}

func TestBuildPlanRejectsSingleSelectTaskInMultiSelection(t *testing.T) {
	items := Catalog("apt", system.Info{})
	if _, err := BuildPlan(items, []string{"app:org.mozilla.firefox", "system:update"}, "apt"); err == nil {
		t.Fatal("single-select task should not be combined")
	}
}
