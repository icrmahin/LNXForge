package toolbox

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/icrmahin/LNXForge/internal/apps"
	"github.com/icrmahin/LNXForge/internal/pkgmgr"
	"github.com/icrmahin/LNXForge/internal/system"
)

type Bundle struct {
	ID          string
	Name        string
	Description string
	PackageKeys []string
}

var bundles = []Bundle{
	{ID: "virtualization", Name: "QEMU / KVM virtualization", Description: "QEMU, libvirt, Virtual Machine Manager and UEFI firmware for local virtual machines.", PackageKeys: []string{"vm-stack"}},
	{ID: "security", Name: "Authorized security lab", Description: "Nmap, Wireshark, tcpdump, DNS tools, traceroute, whois and netcat for systems and networks you own or are authorized to test.", PackageKeys: []string{"security-network"}},
	{ID: "hardware", Name: "Hardware diagnostics", Description: "PCI/USB inventory, disk health, NVMe tools, sensors, firmware and Vulkan diagnostics.", PackageKeys: []string{"hardware-utils"}},
	{ID: "terminal", Name: "Terminal experience", Description: "Zsh, autosuggestions, syntax highlighting, fzf, ripgrep, fd, bat and jq.", PackageKeys: []string{"terminal-tools"}},
	{ID: "desktop", Name: "GNOME desktop utilities", Description: "GNOME Tweaks and the Flatpak Extension Manager. This does not replace your desktop shell.", PackageKeys: []string{"gnome-tweaks"}},
	{ID: "developer", Name: "Developer utilities", Description: "GitHub CLI and Rust Analyzer, in addition to the existing language stacks.", PackageKeys: []string{"developer-utils"}},
}

var runtimeInstallers = map[string]struct {
	URL   string
	Shell string
}{
	"pnpm":    {URL: "https://get.pnpm.io/install.sh", Shell: "sh"},
	"bun":     {URL: "https://bun.com/install", Shell: "bash"},
	"opencode": {URL: "https://opencode.ai/v2/install", Shell: "bash"},
	"hex":     {URL: "https://anoma.ly/hex/install-linux.sh", Shell: "sh"},
}

func Bundles() []Bundle {
	result := make([]Bundle, len(bundles))
	copy(result, bundles)
	for i := range result {
		result[i].PackageKeys = append([]string(nil), result[i].PackageKeys...)
	}
	return result
}

func FindBundle(id string) (Bundle, bool) {
	for _, bundle := range bundles {
		if bundle.ID == id {
			result := bundle
			result.PackageKeys = append([]string(nil), bundle.PackageKeys...)
			return result, true
		}
	}
	return Bundle{}, false
}

func Plan(id, packageManager string) (pkgmgr.Plan, error) {
	bundle, ok := FindBundle(id)
	if !ok {
		return pkgmgr.Plan{}, fmt.Errorf("unknown workstation bundle %q", id)
	}
	return pkgmgr.ResolvePackages(bundle.PackageKeys, packageManager), nil
}

func InstallBundle(id string, manager pkgmgr.Manager) error {
	if !manager.Available() {
		return errors.New("no supported package manager was detected")
	}
	plan, err := Plan(id, manager.Kind)
	if err != nil {
		return err
	}
	if len(plan.Packages) == 0 {
		return fmt.Errorf("no packages in the %q bundle are mapped for %s", id, manager.Kind)
	}
	if len(plan.Unsupported) > 0 {
		fmt.Fprintf(os.Stderr, "LNXForge: skipping unavailable package mappings: %s\n", strings.Join(plan.Unsupported, ", "))
	}
	return manager.Install(plan.Packages)
}

func InstallDesktopTools(info system.Info, manager pkgmgr.Manager) error {
	if !strings.Contains(strings.ToLower(info.Desktop), "gnome") {
		return fmt.Errorf("GNOME Tweaks is intended for GNOME; detected desktop: %s", info.Desktop)
	}
	if err := InstallBundle("desktop", manager); err != nil {
		return err
	}
	if err := apps.Install([]string{"com.mattjakeman.ExtensionManager"}, manager); err != nil {
		return fmt.Errorf("GNOME Tweaks was installed, but Extension Manager could not be installed: %w", err)
	}
	return nil
}

func InstallDeveloperTool(name string, manager pkgmgr.Manager) error {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "pnpm", "bun", "opencode", "hex":
		installer := runtimeInstallers[strings.ToLower(strings.TrimSpace(name))]
		return runOfficialInstaller(installer.URL, installer.Shell)
	case "helix", "hx":
		return installPackageKey("helix", manager)
	case "github-cli", "gh":
		return installPackageKey("github-cli", manager)
	case "terminal":
		return InstallBundle("terminal", manager)
	case "developer":
		return InstallBundle("developer", manager)
	default:
		return fmt.Errorf("unknown developer tool %q; choose pnpm, bun, opencode, hex, helix, github-cli, terminal or developer", name)
	}
}

func InstallAllDeveloperTools(manager pkgmgr.Manager) error {
	if !manager.Available() {
		return errors.New("no supported package manager was detected")
	}
	for _, name := range []string{"terminal", "developer", "helix", "pnpm", "bun", "opencode", "hex"} {
		fmt.Printf("\nLNXForge: installing %s\n", name)
		if err := InstallDeveloperTool(name, manager); err != nil {
			return fmt.Errorf("installing %s: %w", name, err)
		}
	}
	return nil
}

func installPackageKey(key string, manager pkgmgr.Manager) error {
	if !manager.Available() {
		return errors.New("no supported package manager was detected")
	}
	plan := pkgmgr.ResolvePackages([]string{key}, manager.Kind)
	if len(plan.Packages) == 0 {
		return fmt.Errorf("%s is not mapped for package manager %q", key, manager.Kind)
	}
	return manager.Install(plan.Packages)
}

func runOfficialInstaller(source, shell string) error {
	parsed, err := url.Parse(source)
	if err != nil || parsed.Scheme != "https" {
		return fmt.Errorf("refusing non-HTTPS installer URL %q", source)
	}
	allowedHosts := map[string]bool{
		"get.pnpm.io": true,
		"bun.com": true,
		"opencode.ai": true,
		"anoma.ly": true,
	}
	if !allowedHosts[parsed.Hostname()] {
		return fmt.Errorf("installer host %q is not allow-listed", parsed.Hostname())
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return fmt.Errorf("creating installer request: %w", err)
	}
	client := &http.Client{Timeout: 2 * time.Minute}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("downloading official installer from %s: %w", parsed.Hostname(), err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("downloading official installer: HTTP %s", response.Status)
	}

	file, err := os.CreateTemp("", "lnxforge-official-installer-*.sh")
	if err != nil {
		return err
	}
	path := file.Name()
	defer os.Remove(path)
	defer file.Close()
	const maxInstallerSize = 10 << 20
	written, err := io.Copy(file, io.LimitReader(response.Body, maxInstallerSize+1))
	if err != nil {
		return fmt.Errorf("saving official installer: %w", err)
	}
	if written > maxInstallerSize {
		return errors.New("official installer exceeded the 10 MiB safety limit")
	}
	if err := file.Chmod(0o700); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}

	if _, err := exec.LookPath(shell); err != nil {
		return fmt.Errorf("%s is required to run the official installer", shell)
	}
	fmt.Printf("Running the official %s installer from %s\n", filepath.Base(parsed.Path), parsed.Hostname())
	command := exec.Command(shell, path)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("official installer failed: %w", err)
	}
	return nil
}

func ConfigureVirtualization() error {
	systemctl, err := exec.LookPath("systemctl")
	if err != nil {
		return errors.New("virtualization packages are installed, but systemctl is unavailable; enable the libvirt service with your init system")
	}
	service := "libvirtd.service"
	if _, err := exec.Command(systemctl, "list-unit-files", service).Output(); err != nil {
		service = "virtqemud.service"
		if _, checkErr := exec.Command(systemctl, "list-unit-files", service).Output(); checkErr != nil {
			return errors.New("virtualization packages were installed, but no libvirt systemd service was found")
		}
	}
	if err := runPrivileged(systemctl, "enable", "--now", service); err != nil {
		return fmt.Errorf("enabling %s: %w", service, err)
	}

	current, err := user.Current()
	if err != nil {
		return fmt.Errorf("reading current user: %w", err)
	}
	for _, group := range []string{"libvirt", "kvm"} {
		if !groupExists(group) {
			continue
		}
		if userInGroup(current, group) {
			continue
		}
		usermod, lookupErr := exec.LookPath("usermod")
		if lookupErr != nil {
			return fmt.Errorf("group %s exists, but usermod is unavailable", group)
		}
		if err := runPrivileged(usermod, "-aG", group, current.Username); err != nil {
			return fmt.Errorf("adding %s to group %s: %w", current.Username, group, err)
		}
	}
	return nil
}

func runPrivileged(program string, args ...string) error {
	if os.Geteuid() == 0 {
		return exec.Command(program, args...).Run()
	}
	if sudo, err := exec.LookPath("sudo"); err == nil {
		return exec.Command(sudo, append([]string{program}, args...)...).Run()
	}
	if doas, err := exec.LookPath("doas"); err == nil {
		return exec.Command(doas, append([]string{program}, args...)...).Run()
	}
	return errors.New("sudo or doas is required for this system configuration step")
}

func groupExists(name string) bool {
	getent, err := exec.LookPath("getent")
	if err != nil {
		return false
	}
	return exec.Command(getent, "group", name).Run() == nil
}

func userInGroup(current *user.User, name string) bool {
	groups, err := current.GroupIds()
	if err != nil {
		return false
	}
	for _, groupID := range groups {
		group, lookupErr := user.LookupGroupId(groupID)
		if lookupErr == nil && group.Name == name {
			return true
		}
	}
	return false
}

func VirtualizationReport() string {
	var output strings.Builder
	fmt.Fprintln(&output, "LNXForge · Virtualization diagnostics")
	cpuInfo, _ := os.ReadFile("/proc/cpuinfo")
	hasIntel := strings.Contains(string(cpuInfo), "vmx")
	hasAMD := strings.Contains(string(cpuInfo), "svm")
	fmt.Fprintf(&output, "CPU virtualization: %s\n", yesNo(hasIntel || hasAMD))
	fmt.Fprintf(&output, "KVM device (/dev/kvm): %s\n", yesNo(pathExists("/dev/kvm")))
	fmt.Fprintf(&output, "QEMU: %s\n", commandVersion("qemu-system-x86_64", "--version"))
	fmt.Fprintf(&output, "libvirt: %s\n", commandVersion("virsh", "--version"))
	if systemctl, err := exec.LookPath("systemctl"); err == nil {
		active := exec.Command(systemctl, "is-active", "--quiet", "libvirtd.service").Run() == nil
		fmt.Fprintf(&output, "libvirtd service: %s\n", yesNo(active))
	}
	fmt.Fprintln(&output, "Note: add your user to the libvirt/kvm groups if needed, then log out and back in.")
	return output.String()
}

func HardwareReport() string {
	var output strings.Builder
	fmt.Fprintln(&output, "LNXForge · Hardware diagnostics")
	fmt.Fprintf(&output, "Architecture: %s\n", runtime.GOARCH)
	commands := []struct {
		Label string
		Name  string
		Args  []string
	}{
		{Label: "CPU", Name: "lscpu"},
		{Label: "Memory", Name: "free", Args: []string{"-h"}},
		{Label: "Storage", Name: "lsblk", Args: []string{"-o", "NAME,SIZE,TYPE,FSTYPE,MOUNTPOINTS"}},
		{Label: "PCI devices (GPU/network/audio)", Name: "lspci", Args: []string{"-nn"}},
		{Label: "USB devices", Name: "lsusb"},
	}
	for _, item := range commands {
		fmt.Fprintf(&output, "\n%s\n", item.Label)
		path, err := exec.LookPath(item.Name)
		if err != nil {
			fmt.Fprintf(&output, "  not installed (%s)\n", item.Name)
			continue
		}
		result, runErr := exec.Command(path, item.Args...).CombinedOutput()
		if runErr != nil {
			fmt.Fprintf(&output, "  command failed: %v\n", runErr)
		}
		lines := strings.Split(strings.TrimSpace(string(result)), "\n")
		limit := 14
		if len(lines) > limit {
			lines = append(lines[:limit], "... output truncated")
		}
		for _, line := range lines {
			fmt.Fprintf(&output, "  %s\n", line)
		}
	}
	fmt.Fprintln(&output, "\nOptional diagnostics:")
	for _, name := range []string{"inxi", "sensors", "smartctl", "nvme", "fwupdmgr", "vulkaninfo", "nvidia-smi"} {
		path, err := exec.LookPath(name)
		fmt.Fprintf(&output, "  %-12s %s\n", name, yesNo(err == nil))
		if err == nil && name == "sensors" {
			fmt.Fprintf(&output, "  %s\n", strings.TrimSpace(commandOutput(path)))
		}
	}
	return output.String()
}

func commandVersion(name string, args ...string) string {
	path, err := exec.LookPath(name)
	if err != nil {
		return "not installed"
	}
	output, err := exec.Command(path, args...).CombinedOutput()
	if err != nil && len(output) == 0 {
		return "installed"
	}
	return strings.TrimSpace(strings.SplitN(string(output), "\n", 2)[0])
}

func commandOutput(path string) string {
	output, err := exec.Command(path).CombinedOutput()
	if err != nil {
		return "unavailable"
	}
	return strings.TrimSpace(output)
}

func pathExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func yesNo(value bool) string {
	if value {
		return "available"
	}
	return "not detected"
}
