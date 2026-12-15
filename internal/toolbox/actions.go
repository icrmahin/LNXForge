package toolbox

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/icrmahin/LNXForge/internal/pkgmgr"
	"github.com/icrmahin/LNXForge/internal/system"
)

// RunAction runs one of LNXForge's named, reviewed task actions. It does not
// accept arbitrary shell text from a task catalog or configuration file.
func RunAction(action string, manager pkgmgr.Manager, info system.Info) error {
	switch action {
	case "system-update":
		return manager.Update()
	case "system-cleanup":
		return CleanPackageCaches(manager)
	case "virtualization-configure":
		return ConfigureVirtualization()
	case "hardware-report":
		fmt.Print(HardwareReport())
		return nil
	case "virtualization-report":
		fmt.Print(VirtualizationReport())
		return nil
	case "firewall-report":
		fmt.Print(FirewallReport())
		return nil
	case "firewall-baseline":
		return ApplyFirewallBaseline()
	case "lynis-audit":
		return runToolInteractive("lynis", "audit", "system", "--quick")
	case "rkhunter-scan":
		return runToolInteractive("rkhunter", "--check", "--sk")
	case "fstrim-enable":
		return EnableFstrim()
	case "zram-configure":
		return ConfigureZram()
	case "wifi-report":
		fmt.Print(WiFiReport())
		return nil
	case "bluetooth-report":
		fmt.Print(BluetoothReport())
		return nil
	case "bluetooth-enable":
		if manager.Kind == "xbps" {
			return errors.New("automatic Bluetooth service enablement on runit is not implemented; inspect your distribution's runit service setup")
		}
		return EnableSystemdService("bluetooth.service")
	case "monitor-report":
		fmt.Print(MonitorReport(info))
		return nil
	case "services-report":
		fmt.Print(ServicesReport())
		return nil
	case "printer-enable":
		if manager.Kind == "xbps" {
			return errors.New("automatic CUPS service enablement on runit is not implemented; enable the CUPS service using your distribution's runit instructions")
		}
		return EnableSystemdService("cups.service")
	case "ssh-report":
		fmt.Print(SSHReport())
		return nil
	case "timeshift-report":
		if _, err := exec.LookPath("timeshift"); err != nil {
			return errors.New("Timeshift is not installed; select the Timeshift package task first")
		}
		return runToolInteractive("timeshift", "--list")
	default:
		return fmt.Errorf("unknown LNXForge task action %q", action)
	}
}

// CleanPackageCaches removes package-manager download caches only. It does not
// remove installed packages, user caches, logs, trash, or application data.
func CleanPackageCaches(manager pkgmgr.Manager) error {
	if !manager.Available() {
		return errors.New("no supported package manager was detected")
	}
	switch manager.Kind {
	case "apt":
		return runPrivileged(manager.Path, "clean")
	case "dnf":
		return runPrivileged(manager.Path, "clean", "all")
	case "pacman":
		// Pacman asks which cached package versions to retain. Keep its prompt.
		return runPrivileged(manager.Path, "-Sc")
	case "zypper":
		return runPrivileged(manager.Path, "clean", "--all")
	case "apk":
		return runPrivileged(manager.Path, "cache", "clean")
	case "xbps":
		return runPrivileged("xbps-remove", "-O")
	case "eopkg":
		return runPrivileged(manager.Path, "clean")
	default:
		return fmt.Errorf("cache cleanup is not supported for %q", manager.Kind)
	}
}

// EnableFstrim enables the distribution-provided weekly fstrim timer. It does
// not perform an immediate discard operation against mounted filesystems.
func EnableFstrim() error {
	systemctl, err := exec.LookPath("systemctl")
	if err != nil {
		return errors.New("weekly SSD TRIM requires systemd; no systemctl executable was found")
	}
	if err := exec.Command(systemctl, "list-unit-files", "fstrim.timer").Run(); err != nil {
		return errors.New("fstrim.timer is not available; install a systemd build of util-linux first")
	}
	return runPrivileged(systemctl, "enable", "--now", "fstrim.timer")
}

// ConfigureZram installs a conservative per-machine zram configuration. Any
// existing configuration is backed up before it is replaced.
func ConfigureZram() error {
	systemctl, err := exec.LookPath("systemctl")
	if err != nil {
		return errors.New("zram generator configuration requires systemd")
	}
	generator := "/etc/systemd/zram-generator.conf"
	sysctl := "/etc/sysctl.d/99-lnxforge-zram.conf"
	generatorContent := "[zram0]\nzram-size = ram / 2\ncompression-algorithm = zstd\nswap-priority = 100\n"
	sysctlContent := "vm.swappiness = 10\nvm.vfs_cache_pressure = 50\n"

	if err := writeSystemConfig(generator, generatorContent); err != nil {
		return fmt.Errorf("writing zram generator configuration: %w", err)
	}
	if err := writeSystemConfig(sysctl, sysctlContent); err != nil {
		return fmt.Errorf("writing zram sysctl configuration: %w", err)
	}
	if err := runPrivileged(systemctl, "daemon-reload"); err != nil {
		return fmt.Errorf("reloading systemd configuration: %w", err)
	}
	fmt.Println("Zram configuration installed. Reboot to let systemd-zram-generator create the compressed swap device.")
	return nil
}

func writeSystemConfig(destination, content string) error {
	temp, err := os.CreateTemp("", "lnxforge-config-*.conf")
	if err != nil {
		return err
	}
	tempPath := temp.Name()
	defer os.Remove(tempPath)
	if _, err := temp.WriteString(content); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Chmod(0o644); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}

	if _, err := os.Stat(destination); err == nil {
		backup := destination + ".lnxforge.bak." + time.Now().Format("20060102-150405")
		if err := runPrivileged("cp", "-a", destination, backup); err != nil {
			return fmt.Errorf("backing up existing %s to %s: %w", destination, backup, err)
		}
	}
	if err := runPrivileged("install", "-D", "-m", "0644", tempPath, destination); err != nil {
		return err
	}
	return nil
}

// EnableSystemdService enables and starts an existing service unit.
func EnableSystemdService(service string) error {
	systemctl, err := exec.LookPath("systemctl")
	if err != nil {
		return errors.New("service automation currently requires systemd")
	}
	if strings.ContainsAny(service, " \t\n/") || !strings.HasSuffix(service, ".service") {
		return fmt.Errorf("invalid service unit %q", service)
	}
	if err := exec.Command(systemctl, "cat", service).Run(); err != nil {
		return fmt.Errorf("service unit %q does not exist", service)
	}
	return runPrivileged(systemctl, "enable", "--now", service)
}

func ApplyFirewallBaseline() error {
	if ufw, err := exec.LookPath("ufw"); err == nil {
		return applyUFWBaseline(ufw)
	}
	if firewallCmd, err := exec.LookPath("firewall-cmd"); err == nil {
		return applyFirewalldBaseline(firewallCmd)
	}
	return errors.New("neither UFW nor Firewalld is installed; install the firewall tools task first")
}

func applyUFWBaseline(ufw string) error {
	sshPort := detectedSSHPort()
	commands := [][]string{
		{"default", "deny", "incoming"},
		{"default", "allow", "outgoing"},
	}
	if sshPort != "" {
		commands = append(commands, []string{"limit", sshPort + "/tcp"})
	}
	commands = append(commands, []string{"allow", "80/tcp"}, []string{"allow", "443/tcp"})
	for _, args := range commands {
		if err := runPrivileged(ufw, args...); err != nil {
			return fmt.Errorf("applying UFW rule %q: %w", strings.Join(args, " "), err)
		}
	}
	// Do not disable an existing firewall. Enable only after the allow rules
	// and default policies have been written.
	if err := runPrivileged(ufw, "--force", "enable"); err != nil {
		return fmt.Errorf("enabling UFW: %w", err)
	}
	fmt.Println("UFW baseline applied. Review 'ufw status verbose' and add rules for any other services you expose.")
	return nil
}

func applyFirewalldBaseline(firewallCmd string) error {
	if systemctl, err := exec.LookPath("systemctl"); err == nil {
		if err := runPrivileged(systemctl, "enable", "--now", "firewalld.service"); err != nil {
			return fmt.Errorf("starting Firewalld: %w", err)
		}
	}
	if err := runPrivileged(firewallCmd, "--set-default-zone=public"); err != nil {
		return fmt.Errorf("setting Firewalld public zone: %w", err)
	}
	for _, service := range []string{"http", "https"} {
		if err := runPrivileged(firewallCmd, "--permanent", "--zone=public", "--add-service="+service); err != nil {
			return fmt.Errorf("allowing Firewalld service %s: %w", service, err)
		}
	}
	sshPort := detectedSSHPort()
	if sshPort == "22" {
		if err := runPrivileged(firewallCmd, "--permanent", "--zone=public", "--add-service=ssh"); err != nil {
			return fmt.Errorf("allowing Firewalld SSH service: %w", err)
		}
	} else if sshPort != "" {
		if err := runPrivileged(firewallCmd, "--permanent", "--zone=public", "--add-port="+sshPort+"/tcp"); err != nil {
			return fmt.Errorf("allowing Firewalld SSH port %s: %w", sshPort, err)
		}
	} else {
		fmt.Println("No active SSH listener detected; SSH was not opened in the Firewalld baseline.")
	}
	if err := runPrivileged(firewallCmd, "--reload"); err != nil {
		return fmt.Errorf("reloading Firewalld: %w", err)
	}
	fmt.Println("Firewalld public-zone baseline applied (SSH, HTTP and HTTPS allowed). Review the active zone before exposing other services.")
	return nil
}

func detectedSSHPort() string {
	fields := strings.Fields(os.Getenv("SSH_CONNECTION"))
	if len(fields) == 4 {
		if port, err := strconv.Atoi(fields[3]); err == nil && port > 0 && port <= 65535 {
			return strconv.Itoa(port)
		}
	}
	if ss, err := exec.LookPath("ss"); err == nil {
		output, _ := exec.Command(ss, "-ltn").Output()
		for _, line := range strings.Split(string(output), "\n") {
			fields := strings.Fields(line)
			if len(fields) < 4 {
				continue
			}
			local := fields[3]
			if strings.HasSuffix(local, ":22") {
				return "22"
			}
		}
	}
	for _, service := range []string{"sshd.service", "ssh.service"} {
		if systemctl, err := exec.LookPath("systemctl"); err == nil &&
			exec.Command(systemctl, "is-active", "--quiet", service).Run() == nil {
			return "22"
		}
	}
	return ""
}

func runToolInteractive(program string, args ...string) error {
	path, err := exec.LookPath(program)
	if err != nil {
		return fmt.Errorf("%s is not installed; install its matching Security task first", program)
	}
	command := exec.Command(path, args...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := command.Run(); err != nil {
		return fmt.Errorf("%s failed: %w", program, err)
	}
	return nil
}

func FirewallReport() string {
	var output strings.Builder
	fmt.Fprintln(&output, "LNXForge · Firewall status")
	if ufw, err := exec.LookPath("ufw"); err == nil {
		result, runErr := exec.Command(ufw, "status", "verbose").CombinedOutput()
		fmt.Fprintf(&output, "UFW: %s\n", strings.TrimSpace(string(result)))
		if runErr != nil {
			fmt.Fprintf(&output, "UFW status command: %v\n", runErr)
		}
		return output.String()
	}
	if firewallCmd, err := exec.LookPath("firewall-cmd"); err == nil {
		state, stateErr := exec.Command(firewallCmd, "--state").CombinedOutput()
		fmt.Fprintf(&output, "Firewalld state: %s\n", strings.TrimSpace(string(state)))
		zone, zoneErr := exec.Command(firewallCmd, "--get-active-zones").CombinedOutput()
		fmt.Fprintf(&output, "Active zones:\n%s\n", strings.TrimSpace(string(zone)))
		if stateErr != nil || zoneErr != nil {
			fmt.Fprintln(&output, "One or more Firewalld status commands failed.")
		}
		return output.String()
	}
	fmt.Fprintln(&output, "No UFW or Firewalld executable found.")
	return output.String()
}

func WiFiReport() string {
	var output strings.Builder
	fmt.Fprintln(&output, "LNXForge · Wi-Fi status")
	nmcli, err := exec.LookPath("nmcli")
	if err != nil {
		fmt.Fprintln(&output, "NetworkManager CLI (nmcli) is not installed.")
		return output.String()
	}
	for _, args := range [][]string{{"radio", "all"}, {"device", "status"}} {
		result, runErr := exec.Command(nmcli, args...).CombinedOutput()
		fmt.Fprintf(&output, "\n$ nmcli %s\n%s\n", strings.Join(args, " "), strings.TrimSpace(string(result)))
		if runErr != nil {
			fmt.Fprintf(&output, "Command failed: %v\n", runErr)
		}
	}
	return output.String()
}

func BluetoothReport() string {
	var output strings.Builder
	fmt.Fprintln(&output, "LNXForge · Bluetooth status")
	bluetoothctl, err := exec.LookPath("bluetoothctl")
	if err != nil {
		fmt.Fprintln(&output, "BlueZ bluetoothctl is not installed.")
		return output.String()
	}
	for _, args := range [][]string{{"show"}, {"devices"}} {
		result, runErr := exec.Command(bluetoothctl, args...).CombinedOutput()
		fmt.Fprintf(&output, "\n$ bluetoothctl %s\n%s\n", strings.Join(args, " "), strings.TrimSpace(string(result)))
		if runErr != nil {
			fmt.Fprintf(&output, "Command failed: %v\n", runErr)
		}
	}
	return output.String()
}

func MonitorReport(info system.Info) string {
	var output strings.Builder
	fmt.Fprintf(&output, "LNXForge · Display status (%s / %s)\n", info.Desktop, info.SessionType)
	commands := []struct {
		Name string
		Args []string
	}{
		{Name: "xrandr", Args: []string{"--query"}},
		{Name: "wlr-randr"},
		{Name: "hyprctl", Args: []string{"monitors", "all"}},
		{Name: "kscreen-doctor", Args: []string{"-o"}},
	}
	found := false
	for _, item := range commands {
		path, err := exec.LookPath(item.Name)
		if err != nil {
			continue
		}
		result, runErr := exec.Command(path, item.Args...).CombinedOutput()
		if runErr != nil && len(result) == 0 {
			continue
		}
		found = true
		fmt.Fprintf(&output, "\n$ %s %s\n%s\n", item.Name, strings.Join(item.Args, " "), strings.TrimSpace(string(result)))
	}
	if !found {
		fmt.Fprintln(&output, "No supported display inspection utility found (xrandr, wlr-randr, hyprctl or kscreen-doctor).")
	}
	return output.String()
}

func ServicesReport() string {
	var output strings.Builder
	fmt.Fprintln(&output, "LNXForge · Service diagnostics")
	if systemctl, err := exec.LookPath("systemctl"); err == nil {
		for _, args := range [][]string{{"--failed", "--no-pager"}, {"list-units", "--type=service", "--state=running", "--no-pager"}} {
			result, runErr := exec.Command(systemctl, args...).CombinedOutput()
			fmt.Fprintf(&output, "\n$ systemctl %s\n%s\n", strings.Join(args, " "), strings.TrimSpace(string(result)))
			if runErr != nil {
				fmt.Fprintf(&output, "Command failed: %v\n", runErr)
			}
		}
		return output.String()
	}
	if rcStatus, err := exec.LookPath("rc-status"); err == nil {
		result, runErr := exec.Command(rcStatus, "--all").CombinedOutput()
		fmt.Fprintf(&output, "%s\n", strings.TrimSpace(string(result)))
		if runErr != nil {
			fmt.Fprintf(&output, "rc-status failed: %v\n", runErr)
		}
		return output.String()
	}
	fmt.Fprintln(&output, "No supported service manager command found.")
	return output.String()
}

func SSHReport() string {
	var output strings.Builder
	fmt.Fprintln(&output, "LNXForge · SSH client status")
	if ssh, err := exec.LookPath("ssh"); err == nil {
		version, _ := exec.Command(ssh, "-V").CombinedOutput()
		fmt.Fprintf(&output, "Client: %s\n", strings.TrimSpace(string(version)))
	} else {
		fmt.Fprintln(&output, "OpenSSH client is not installed.")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return output.String()
	}
	config := filepathJoin(home, ".ssh", "config")
	if raw, readErr := os.ReadFile(config); readErr == nil {
		fmt.Fprintln(&output, "Host aliases:")
		for _, line := range strings.Split(string(raw), "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 2 && strings.EqualFold(fields[0], "Host") {
				for _, alias := range fields[1:] {
					if alias != "*" && !strings.ContainsAny(alias, "?*") {
						fmt.Fprintf(&output, "  %s\n", alias)
					}
				}
			}
		}
	}
	for _, key := range []string{"id_ed25519.pub", "id_rsa.pub", "id_ecdsa.pub"} {
		if _, statErr := os.Stat(filepathJoin(home, ".ssh", key)); statErr == nil {
			fmt.Fprintf(&output, "Public key: %s\n", key)
		}
	}
	return output.String()
}

func filepathJoin(parts ...string) string {
	return strings.Join(parts, string(os.PathSeparator))
}
