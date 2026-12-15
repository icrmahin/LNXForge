package toolbox

import "testing"

func TestBundlePlansContainExpectedPackages(t *testing.T) {
	tests := []struct {
		bundle  string
		manager string
		want    string
	}{
		{bundle: "virtualization", manager: "apt", want: "qemu-system-x86"},
		{bundle: "virtualization", manager: "dnf", want: "@virtualization"},
		{bundle: "security", manager: "pacman", want: "nmap"},
		{bundle: "hardware", manager: "zypper", want: "smartmontools"},
		{bundle: "terminal", manager: "apt", want: "zsh"},
	}
	for _, test := range tests {
		plan, err := Plan(test.bundle, test.manager)
		if err != nil {
			t.Fatalf("Plan(%q, %q): %v", test.bundle, test.manager, err)
		}
		found := false
		for _, name := range plan.Packages {
			if name == test.want {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("Plan(%q, %q) packages %v does not contain %q", test.bundle, test.manager, plan.Packages, test.want)
		}
	}
}

func TestPlanRejectsUnknownBundle(t *testing.T) {
	if _, err := Plan("unrestricted", "apt"); err == nil {
		t.Fatal("expected unknown bundle error")
	}
}
