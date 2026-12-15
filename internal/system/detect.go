package system

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

// Info describes the host without making assumptions about its desktop environment.
type Info struct {
	PrettyName         string
	ID                 string
	IDLike             string
	VersionID          string
	Architecture       string
	Kernel             string
	Desktop            string
	DesktopRaw         string
	Shell              string
	SessionType        string
	PackageManager     string
	PackageManagerPath string
}

func Detect() Info {
	values := readOSRelease("/etc/os-release")
	pretty := values["PRETTY_NAME"]
	if pretty == "" { pretty = values["NAME"] }
	if pretty == "" { pretty = "Unknown Linux distribution" }

	kernel := commandOutput("uname", "-r")
	if kernel == "" { kernel = "Unknown" }

	pmName, pmPath := detectPackageManager(values["ID"], values["ID_LIKE"])
	desktopRaw := firstNonEmpty(os.Getenv("XDG_CURRENT_DESKTOP"), os.Getenv("DESKTOP_SESSION"), os.Getenv("XDG_SESSION_DESKTOP"))

	return Info{
		PrettyName: pretty, ID: values["ID"], IDLike: values["ID_LIKE"],
		VersionID: values["VERSION_ID"], Architecture: runtime.GOARCH,
		Kernel: kernel, Desktop: normalizeDesktop(desktopRaw), DesktopRaw: desktopRaw,
		Shell: shellName(os.Getenv("SHELL")),
		SessionType: firstNonEmpty(os.Getenv("XDG_SESSION_TYPE"), "Unknown"),
		PackageManager: pmName, PackageManagerPath: pmPath,
	}
}

func readOSRelease(path string) map[string]string {
	values := make(map[string]string)
	file, err := os.Open(path)
	if err != nil { return values }
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") { continue }
		key, value, ok := strings.Cut(line, "=")
		if !ok { continue }
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		value = strings.Trim(value, "\"'")
		values[key] = value
	}
	return values
}

func detectPackageManager(id, idLike string) (string, string) {
	ids := strings.Fields(strings.ToLower(id + " " + idLike))
	preferred := map[string][]string{
		"apt": {"debian", "ubuntu", "linuxmint", "pop", "elementary", "zorin", "kali"},
		"dnf": {"fedora", "rhel", "centos", "rocky", "almalinux", "ol"},
		"pacman": {"arch", "manjaro", "endeavouros"},
		"zypper": {"opensuse", "opensuse-leap", "opensuse-tumbleweed", "suse"},
		"apk": {"alpine"},
		"xbps": {"void", "voidlinux"},
		"eopkg": {"solus"},
	}
	for manager, supported := range preferred {
		for _, candidate := range ids {
			for _, supportedID := range supported {
				if candidate == supportedID || strings.HasPrefix(candidate, supportedID+"-") {
					if path, err := lookUpManager(manager); err == nil { return manager, path }
				}
			}
		}
	}
	for _, manager := range []string{"apt-get", "nala", "dnf", "dnf5", "pacman", "zypper", "apk", "xbps-install", "eopkg"} {
		if path, err := exec.LookPath(manager); err == nil {
			name := manager
			switch manager {
			case "apt-get", "nala": name = "apt"
			case "dnf5": name = "dnf"
			case "xbps-install": name = "xbps"
			}
			return name, path
		}
	}
	return "Not detected", ""
}

func lookUpManager(manager string) (string, error) {
	switch manager {
	case "dnf":
		if path, err := exec.LookPath("dnf"); err == nil { return path, nil }
		return exec.LookPath("dnf5")
	case "apt":
		if path, err := exec.LookPath("apt-get"); err == nil { return path, nil }
		return exec.LookPath("nala")
	case "xbps":
		return exec.LookPath("xbps-install")
	default:
		return exec.LookPath(manager)
	}
}

func normalizeDesktop(value string) string {
	lower := strings.ToLower(value)
	switch {
	case strings.Contains(lower, "gnome"): return "GNOME"
	case strings.Contains(lower, "plasma"), strings.Contains(lower, "kde"): return "KDE Plasma"
	case strings.Contains(lower, "xfce"): return "XFCE"
	case strings.Contains(lower, "cinnamon"): return "Cinnamon"
	case strings.Contains(lower, "mate"): return "MATE"
	case strings.Contains(lower, "budgie"): return "Budgie"
	case strings.Contains(lower, "lxqt"): return "LXQt"
	case strings.Contains(lower, "lxde"): return "LXDE"
	case strings.Contains(lower, "hyprland"): return "Hyprland"
	case strings.Contains(lower, "sway"): return "Sway"
	case value == "": return "Unknown / TTY"
	default: return value
	}
}

func shellName(value string) string {
	if value == "" { return "Unknown" }
	return filepath.Base(value)
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if strings.TrimSpace(value) != "" { return strings.TrimSpace(value) }
	}
	return "Unknown"
}

func commandOutput(name string, args ...string) string {
	output, err := exec.Command(name, args...).Output()
	if err != nil { return "" }
	return strings.TrimSpace(string(output))
}
