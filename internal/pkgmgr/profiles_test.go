package pkgmgr

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestBuildPlanDeduplicatesPackages(t *testing.T) {
	plan := BuildPlan([]string{"javascript", "nextjs", "expo"}, "dnf")
	want := []string{"android-tools", "java-devel", "nodejs", "npm"}
	if !reflect.DeepEqual(plan.Packages, want) { t.Fatalf("packages = %#v; want %#v", plan.Packages, want) }
}

func TestBuildPlanUsesDistributionPackageNames(t *testing.T) {
	plan := BuildPlan([]string{"essentials", "python"}, "apt")
	for _, required := range []string{"build-essential", "ca-certificates", "python3", "python3-pip", "python3-venv"} {
		if !contains(plan.Packages, required) { t.Errorf("package plan is missing %q: %#v", required, plan.Packages) }
	}
	if len(plan.Unsupported) != 0 { t.Fatalf("unexpected unsupported packages: %#v", plan.Unsupported) }
}

func TestBuildPlanReportsUnsupportedManager(t *testing.T) {
	plan := BuildPlan([]string{"essentials"}, "unknown")
	if len(plan.Packages) != 0 || len(plan.Unsupported) == 0 { t.Fatalf("expected unsupported packages, got %#v", plan) }
}

func TestInstallArgs(t *testing.T) {
	cases := map[string][]string{
		"apt": {"install", "-y", "--no-install-recommends", "git"},
		"dnf": {"install", "-y", "git"},
		"pacman": {"-Syu", "--needed", "--noconfirm", "git"},
		"zypper": {"--non-interactive", "install", "-y", "git"},
	}
	for manager, expected := range cases {
		actual := New(manager, "/usr/bin/manager").installArgs([]string{"git"})
		if !reflect.DeepEqual(actual, expected) { t.Errorf("%s args = %#v; want %#v", manager, actual, expected) }
	}
}

func contains(values []string, target string) bool {
	for _, value := range values { if value == target { return true } }
	return false
}

func TestInstallRunsAPTWithExpectedArguments(t *testing.T) {
	dir := t.TempDir()
	logPath := dir + "/calls.log"
	aptPath := dir + "/apt-get"
	script := "#!/bin/sh\nprintf '%s\\n' \"$*\" >> \"$LNXFORGE_TEST_LOG\"\n"
	if err := os.WriteFile(aptPath, []byte(script), 0o700); err != nil { t.Fatal(err) }
	sudoPath := dir + "/sudo"
	sudoScript := "#!/bin/sh\nexec \"$@\"\n"
	if err := os.WriteFile(sudoPath, []byte(sudoScript), 0o700); err != nil { t.Fatal(err) }
	t.Setenv("LNXFORGE_TEST_LOG", logPath)
	t.Setenv("PATH", dir)
	manager := New("apt", aptPath)
	if err := manager.Install([]string{"curl", "git"}); err != nil { t.Fatalf("Install() error = %v", err) }
	calls, err := os.ReadFile(logPath)
	if err != nil { t.Fatal(err) }
	got := string(calls)
	if !strings.Contains(got, "update\n") { t.Fatalf("expected apt metadata refresh, calls: %q", got) }
	if !strings.Contains(got, "install -y --no-install-recommends curl git\n") { t.Fatalf("expected package install invocation, calls: %q", got) }
}

func TestRemovePreviewArgs(t *testing.T) {
	cases := map[string][]string{
		"apt": {"-s", "remove", "--", "old-tool"},
		"dnf": {"remove", "--assumeno", "--setopt=clean_requirements_on_remove=False", "old-tool"},
		"pacman": {"-R", "--print", "old-tool"},
		"zypper": {"--non-interactive", "remove", "--dry-run", "old-tool"},
	}
	for manager, want := range cases {
		got, err := New(manager, "/usr/bin/manager").removePreviewArgs([]string{"old-tool"})
		if err != nil { t.Fatalf("%s preview args error: %v", manager, err) }
		if !reflect.DeepEqual(got, want) { t.Errorf("%s preview args = %#v; want %#v", manager, got, want) }
	}
	if _, err := New("unsupported", "/usr/bin/manager").removePreviewArgs([]string{"old-tool"}); err == nil {
		t.Fatal("unsupported package manager was accepted")
	}
}

func TestValidateProfileIDs(t *testing.T) {
	if err := ValidateProfileIDs([]string{"javascript", "expo", "javascript"}); err != nil {
		t.Fatalf("valid stacks rejected: %v", err)
	}
	if err := ValidateProfileIDs([]string{"made-up-stack"}); err == nil {
		t.Fatal("unknown stack accepted")
	}
}

func TestPreviewRemoveAcceptsDNFAssumeNoSimulation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dnf")
	script := "#!/bin/sh\nprintf '%s\\n' 'Transaction Summary' 'Removing: old-tool' 'Operation aborted.'\nexit 1\n"
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil { t.Fatal(err) }
	preview, err := New("dnf", path).PreviewRemove([]string{"old-tool"})
	if err != nil { t.Fatalf("expected --assumeno abort to be treated as successful preview: %v", err) }
	if !strings.Contains(preview, "Removing: old-tool") { t.Fatalf("preview did not include removal transaction: %q", preview) }
}

func TestPreviewRemoveRejectsFailedSimulation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "dnf")
	script := "#!/bin/sh\nprintf '%s\\n' 'Error: repository metadata unavailable'\nexit 1\n"
	if err := os.WriteFile(path, []byte(script), 0o700); err != nil { t.Fatal(err) }
	if _, err := New("dnf", path).PreviewRemove([]string{"old-tool"}); err == nil {
		t.Fatal("failed DNF simulation was accepted")
	}
}

func TestInstallArgsSupportsAlpineVoidAndSolus(t *testing.T) {
	cases := map[string][]string{
		"apk": {"add", "--no-cache", "git"},
		"xbps": {"install", "-Sy", "git"},
		"eopkg": {"install", "-y", "git"},
	}
	for manager, want := range cases {
		got := New(manager, "/usr/bin/manager").installArgs([]string{"git"})
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%s install args = %#v; want %#v", manager, got, want)
		}
	}
}

func TestExtendedPackageMappings(t *testing.T) {
	for _, manager := range []string{"apt", "dnf", "pacman", "zypper", "apk", "xbps", "eopkg"} {
		plan := ResolvePackages([]string{"fstrim-utils"}, manager)
		if len(plan.Packages) == 0 {
			t.Errorf("fstrim-utils has no package mapping for %s", manager)
		}
	}
}
