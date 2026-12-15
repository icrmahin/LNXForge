package pkgmgr

import (
	"fmt"
	"sort"
)

type Profile struct {
	ID          string
	Name        string
	Description string
	Packages    []string
	Default     bool
	Note        string
}

type packageDefinition struct {
	Label string
	Names map[string][]string
}

var packageCatalog = map[string]packageDefinition{
	"git": {Label: "Git", Names: map[string][]string{"apt": {"git"}, "dnf": {"git"}, "pacman": {"git"}, "zypper": {"git"}}},
	"curl": {Label: "curl", Names: map[string][]string{"apt": {"curl"}, "dnf": {"curl"}, "pacman": {"curl"}, "zypper": {"curl"}}},
	"wget": {Label: "Wget", Names: map[string][]string{"apt": {"wget"}, "dnf": {"wget"}, "pacman": {"wget"}, "zypper": {"wget"}}},
	"ca-certificates": {Label: "CA certificates", Names: map[string][]string{"apt": {"ca-certificates"}, "dnf": {"ca-certificates"}, "pacman": {"ca-certificates"}, "zypper": {"ca-certificates"}}},
	"archive-tools": {Label: "Archive tools", Names: map[string][]string{"apt": {"unzip", "zip"}, "dnf": {"unzip", "zip"}, "pacman": {"unzip", "zip"}, "zypper": {"unzip", "zip"}}},
	"jq": {Label: "jq", Names: map[string][]string{"apt": {"jq"}, "dnf": {"jq"}, "pacman": {"jq"}, "zypper": {"jq"}}},
	"build-tools": {Label: "Native build tools", Names: map[string][]string{"apt": {"build-essential", "pkg-config"}, "dnf": {"gcc", "gcc-c++", "make", "pkgconf-pkg-config"}, "pacman": {"base-devel", "pkgconf"}, "zypper": {"gcc", "gcc-c++", "make", "pkg-config"}}},
	"node": {Label: "Node.js and npm", Names: map[string][]string{"apt": {"nodejs", "npm"}, "dnf": {"nodejs", "npm"}, "pacman": {"nodejs", "npm"}, "zypper": {"nodejs", "npm"}}},
	"python": {Label: "Python", Names: map[string][]string{"apt": {"python3", "python3-pip", "python3-venv"}, "dnf": {"python3", "python3-pip"}, "pacman": {"python", "python-pip"}, "zypper": {"python3", "python3-pip"}}},
	"rust": {Label: "Rust toolchain", Names: map[string][]string{"apt": {"rustc", "cargo"}, "dnf": {"rust", "cargo"}, "pacman": {"rust"}, "zypper": {"rust", "cargo"}}},
	"go": {Label: "Go", Names: map[string][]string{"apt": {"golang-go"}, "dnf": {"golang"}, "pacman": {"go"}, "zypper": {"go"}}},
	"java": {Label: "OpenJDK development kit", Names: map[string][]string{"apt": {"default-jdk"}, "dnf": {"java-devel"}, "pacman": {"jdk-openjdk"}, "zypper": {"java-21-openjdk-devel"}}},
	"android-tools": {Label: "Android platform tools", Names: map[string][]string{"apt": {"adb", "fastboot"}, "dnf": {"android-tools"}, "pacman": {"android-tools"}, "zypper": {"android-tools"}}},
	"flutter-prerequisites": {Label: "Flutter Linux prerequisites", Names: map[string][]string{"apt": {"xz-utils", "libglu1-mesa"}, "dnf": {"xz", "mesa-libGLU"}, "pacman": {"xz", "glu"}, "zypper": {"xz", "Mesa-libGLU"}}},
	"podman": {Label: "Podman", Names: map[string][]string{"apt": {"podman"}, "dnf": {"podman"}, "pacman": {"podman"}, "zypper": {"podman"}}},
	"ripgrep": {Label: "ripgrep", Names: map[string][]string{"apt": {"ripgrep"}, "dnf": {"ripgrep"}, "pacman": {"ripgrep"}, "zypper": {"ripgrep"}}},
	"fzf": {Label: "fzf", Names: map[string][]string{"apt": {"fzf"}, "dnf": {"fzf"}, "pacman": {"fzf"}, "zypper": {"fzf"}}},
	"flatpak": {Label: "Flatpak", Names: map[string][]string{"apt": {"flatpak"}, "dnf": {"flatpak"}, "pacman": {"flatpak"}, "zypper": {"flatpak"}}},
	"sassc": {Label: "Sass compiler", Names: map[string][]string{"apt": {"sassc"}, "dnf": {"sassc"}, "pacman": {"sassc"}, "zypper": {"sassc"}}},
	"theme-build": {Label: "GTK theme build dependencies", Names: map[string][]string{
		"apt": {"sassc", "libglib2.0-dev", "libxml2-utils", "gtk2-engines-murrine"},
		"dnf": {"sassc", "glib2-devel", "libxml2", "gtk-murrine-engine"},
		"pacman": {"sassc", "glib2", "gtk-engine-murrine"},
		"zypper": {"sassc", "glib2-devel", "libxml2-tools", "gtk2-engine-murrine"},
	}},

	"helix": {Label: "Helix terminal editor", Names: map[string][]string{"apt": {"helix"}, "dnf": {"helix"}, "pacman": {"helix"}, "zypper": {"helix"}}},
	"github-cli": {Label: "GitHub CLI", Names: map[string][]string{"apt": {"gh"}, "dnf": {"gh"}, "pacman": {"github-cli"}, "zypper": {"gh"}}},
	"zsh": {Label: "Zsh shell", Names: map[string][]string{"apt": {"zsh"}, "dnf": {"zsh"}, "pacman": {"zsh"}, "zypper": {"zsh"}}},
	"zsh-plugins": {Label: "Zsh autosuggestions and syntax highlighting", Names: map[string][]string{"apt": {"zsh-autosuggestions", "zsh-syntax-highlighting"}, "dnf": {"zsh-autosuggestions", "zsh-syntax-highlighting"}, "pacman": {"zsh-autosuggestions", "zsh-syntax-highlighting"}, "zypper": {"zsh-autosuggestions", "zsh-syntax-highlighting"}}},
	"fastfetch": {Label: "Fastfetch system summary", Names: map[string][]string{"dnf": {"fastfetch"}, "pacman": {"fastfetch"}, "zypper": {"fastfetch"}}},
	"fd": {Label: "fd file finder", Names: map[string][]string{"apt": {"fd-find"}, "dnf": {"fd-find"}, "pacman": {"fd"}, "zypper": {"fd"}}},
	"bat": {Label: "bat syntax-highlighting pager", Names: map[string][]string{"apt": {"bat"}, "dnf": {"bat"}, "pacman": {"bat"}, "zypper": {"bat"}}},
	"gnome-tweaks": {Label: "GNOME Tweaks", Names: map[string][]string{"apt": {"gnome-tweaks"}, "dnf": {"gnome-tweaks"}, "pacman": {"gnome-tweaks"}, "zypper": {"gnome-tweaks"}}},
	"vm-stack": {Label: "QEMU, KVM, libvirt and Virtual Machine Manager", Names: map[string][]string{
		"apt": {"qemu-system-x86", "qemu-utils", "libvirt-daemon-system", "libvirt-clients", "virtinst", "virt-manager", "ovmf"},
		"dnf": {"@virtualization", "virt-manager"},
		"pacman": {"qemu-full", "libvirt", "virt-manager", "edk2-ovmf", "dnsmasq"},
		"zypper": {"qemu", "libvirt", "virt-manager", "virt-install", "ovmf"},
	}},
	"security-network": {Label: "Authorized network security and packet-analysis tools", Names: map[string][]string{
		"apt": {"nmap", "wireshark", "tcpdump", "traceroute", "whois", "dnsutils", "netcat-openbsd"},
		"dnf": {"nmap", "wireshark", "tcpdump", "traceroute", "whois", "bind-utils", "nmap-ncat"},
		"pacman": {"nmap", "wireshark-cli", "tcpdump", "traceroute", "whois", "bind", "openbsd-netcat"},
		"zypper": {"nmap", "wireshark", "tcpdump", "traceroute", "whois", "bind-utils", "netcat-openbsd"},
	}},
	"hardware-utils": {Label: "Hardware inspection, storage health and sensor utilities", Names: map[string][]string{
		"apt": {"pciutils", "usbutils", "lshw", "smartmontools", "nvme-cli", "lm-sensors", "inxi", "fwupd", "vulkan-tools"},
		"dnf": {"pciutils", "usbutils", "lshw", "smartmontools", "nvme-cli", "lm_sensors", "inxi", "fwupd", "vulkan-tools"},
		"pacman": {"pciutils", "usbutils", "lshw", "smartmontools", "nvme-cli", "lm_sensors", "inxi", "fwupd", "vulkan-tools"},
		"zypper": {"pciutils", "usbutils", "lshw", "smartmontools", "nvme-cli", "sensors", "inxi", "fwupd", "vulkan-tools"},
	}},
	"terminal-tools": {Label: "Terminal utilities and Zsh plugins", Names: map[string][]string{
		"apt": {"zsh", "zsh-autosuggestions", "zsh-syntax-highlighting", "fzf", "ripgrep", "fd-find", "bat", "jq"},
		"dnf": {"zsh", "zsh-autosuggestions", "zsh-syntax-highlighting", "fzf", "ripgrep", "fd-find", "bat", "jq"},
		"pacman": {"zsh", "zsh-autosuggestions", "zsh-syntax-highlighting", "fzf", "ripgrep", "fd", "bat", "jq"},
		"zypper": {"zsh", "zsh-autosuggestions", "zsh-syntax-highlighting", "fzf", "ripgrep", "fd", "bat", "jq"},
	}},
	"developer-utils": {Label: "GitHub CLI and Rust language tooling", Names: map[string][]string{
		"apt": {"gh", "rust-analyzer"},
		"dnf": {"gh", "rust-analyzer"},
		"pacman": {"github-cli", "rust-analyzer"},
		"zypper": {"gh", "rust-analyzer"},
	}},

	"security-audit": {Label: "Lynis and rkhunter host audit tools", Names: map[string][]string{
		"apt": {"lynis", "rkhunter"},
		"dnf": {"lynis", "rkhunter"},
		"pacman": {"lynis", "rkhunter"},
		"zypper": {"lynis", "rkhunter"},
		"apk": {"lynis", "rkhunter"},
		"xbps": {"lynis", "rkhunter"},
		"eopkg": {"lynis", "rkhunter"},
	}},
	"firewall-tools": {Label: "UFW or Firewalld", Names: map[string][]string{
		"apt": {"ufw"},
		"dnf": {"firewalld"},
		"pacman": {"ufw"},
		"zypper": {"firewalld"},
		"apk": {"ufw"},
		"xbps": {"ufw"},
		"eopkg": {"ufw"},
	}},
	"gaming-runtime": {Label: "Gaming runtime, Wine, GameMode and MangoHud", Names: map[string][]string{
		"apt": {"wine", "winetricks", "gamemode", "mangohud"},
		"dnf": {"wine", "winetricks", "gamemode", "mangohud"},
		"pacman": {"wine", "winetricks", "gamemode", "mangohud"},
		"zypper": {"wine", "winetricks", "gamemode", "mangohud"},
		"apk": {"wine", "winetricks", "gamemode", "mangohud"},
		"xbps": {"wine", "winetricks", "gamemode", "mangohud"},
	}},
	"multimedia-codecs": {Label: "Multimedia codecs and GStreamer plugins", Names: map[string][]string{
		"apt": {"ffmpeg", "gstreamer1.0-libav", "gstreamer1.0-plugins-good", "gstreamer1.0-plugins-bad", "gstreamer1.0-plugins-ugly"},
		"dnf": {"ffmpeg-free", "gstreamer1-plugins-good", "gstreamer1-plugins-bad-free", "gstreamer1-plugins-base"},
		"pacman": {"ffmpeg", "gst-plugins-good", "gst-plugins-bad", "gst-plugins-ugly"},
		"zypper": {"ffmpeg", "gstreamer-plugins-good", "gstreamer-plugins-bad", "gstreamer-plugins-base"},
	}},
	"pipewire-audio": {Label: "PipeWire, WirePlumber and PulseAudio compatibility", Names: map[string][]string{
		"apt": {"pipewire", "pipewire-audio", "pipewire-pulse", "wireplumber"},
		"dnf": {"pipewire", "pipewire-alsa", "pipewire-pulseaudio", "wireplumber"},
		"pacman": {"pipewire", "pipewire-alsa", "pipewire-pulse", "wireplumber"},
		"zypper": {"pipewire", "pipewire-pulseaudio", "wireplumber"},
	}},
	"fstrim-utils": {Label: "util-linux SSD TRIM utility", Names: map[string][]string{
		"apt": {"util-linux"}, "dnf": {"util-linux"}, "pacman": {"util-linux"}, "zypper": {"util-linux"},
		"apk": {"util-linux"}, "xbps": {"util-linux"}, "eopkg": {"util-linux"},
	}},
	"zram-generator": {Label: "systemd zram generator", Names: map[string][]string{
		"apt": {"systemd-zram-generator"}, "dnf": {"zram-generator"}, "pacman": {"zram-generator"},
		"zypper": {"zram-generator"}, "apk": {"zram-generator"}, "xbps": {"zram-generator"}, "eopkg": {"zram-generator"},
	}},
	"printer-stack": {Label: "CUPS printing service and printer settings", Names: map[string][]string{
		"apt": {"cups", "cups-client", "system-config-printer"},
		"dnf": {"cups", "system-config-printer"},
		"pacman": {"cups", "system-config-printer"},
		"zypper": {"cups", "cups-client", "system-config-printer"},
		"apk": {"cups", "cups-filters"}, "xbps": {"cups", "cups-filters"}, "eopkg": {"cups"},
	}},
	"bluetooth-stack": {Label: "BlueZ Bluetooth stack", Names: map[string][]string{
		"apt": {"bluez", "bluez-tools"}, "dnf": {"bluez"}, "pacman": {"bluez", "bluez-utils"},
		"zypper": {"bluez"}, "apk": {"bluez"}, "xbps": {"bluez"}, "eopkg": {"bluez"},
	}},
	"monitor-tools": {Label: "Display inspection and monitor tools", Names: map[string][]string{
		"apt": {"x11-xserver-utils"}, "dnf": {"xrandr"}, "pacman": {"xorg-xrandr"},
		"zypper": {"xrandr"}, "apk": {"xrandr"}, "xbps": {"xrandr"},
	}},
	"timeshift": {Label: "Timeshift system snapshot utility", Names: map[string][]string{
		"apt": {"timeshift"}, "pacman": {"timeshift"}, "zypper": {"timeshift"}, "xbps": {"timeshift"},
	}},
	"ssh-utils": {Label: "OpenSSH client utilities", Names: map[string][]string{
		"apt": {"openssh-client"}, "dnf": {"openssh-clients"}, "pacman": {"openssh"},
		"zypper": {"openssh-clients"}, "apk": {"openssh-client"}, "xbps": {"openssh"},
		"eopkg": {"openssh"},
	}},
	"gaming-launcher-prerequisites": {Label: "GPU and Vulkan inspection tools", Names: map[string][]string{
		"apt": {"mesa-vulkan-drivers", "vulkan-tools"}, "dnf": {"vulkan-loader", "vulkan-tools"},
		"pacman": {"vulkan-icd-loader", "vulkan-tools"}, "zypper": {"vulkan-tools"},
	}},
}

var profiles = []Profile{
	{ID: "essentials", Name: "Developer essentials", Description: "Git, networking tools, archives and native build tools.", Packages: []string{"git", "curl", "wget", "ca-certificates", "archive-tools", "build-tools"}, Default: true},
	{ID: "javascript", Name: "JavaScript / TypeScript", Description: "Node.js and npm for modern JavaScript development.", Packages: []string{"node"}, Note: "Use lnx devtools install pnpm|bun to add the official user-level JavaScript package managers."},
	{ID: "nextjs", Name: "Next.js / React", Description: "Node.js prerequisites for React, Next.js and frontend projects.", Packages: []string{"node"}},
	{ID: "expo", Name: "Expo / React Native", Description: "Node.js, OpenJDK and Android platform tools.", Packages: []string{"node", "java", "android-tools"}, Note: "The Android SDK and emulator are not installed by this first release."},
	{ID: "python", Name: "Python", Description: "Python 3, pip and virtual-environment support.", Packages: []string{"python"}},
	{ID: "rust", Name: "Rust", Description: "Rust compiler and Cargo package manager.", Packages: []string{"rust"}},
	{ID: "go", Name: "Go", Description: "Go programming language toolchain.", Packages: []string{"go"}},
	{ID: "flutter", Name: "Flutter / Android", Description: "Linux prerequisites for Flutter and Android development.", Packages: []string{"git", "curl", "archive-tools", "flutter-prerequisites", "java", "android-tools"}, Note: "Installs prerequisites only. Flutter SDK, Android SDK and emulator setup are separate guided tasks."},
	{ID: "containers", Name: "Containers / DevOps", Description: "Podman and command-line utilities for development workflows.", Packages: []string{"podman", "jq", "ripgrep", "fzf"}},
}

func Profiles() []Profile {
	result := make([]Profile, len(profiles))
	copy(result, profiles)
	return result
}

type Plan struct {
	Packages     []string
	Unsupported  []string
	Descriptions []string
}

func BuildPlan(profileIDs []string, manager string) Plan {
	selected := make(map[string]bool, len(profileIDs))
	for _, id := range profileIDs { selected[id] = true }
	var keys []string
	for _, profile := range profiles {
		if selected[profile.ID] { keys = append(keys, profile.Packages...) }
	}
	return buildLogicalPlan(keys, manager)
}

func buildLogicalPlan(logicalKeys []string, manager string) Plan {
	logical := make(map[string]bool)
	for _, key := range logicalKeys { logical[key] = true }
	keys := make([]string, 0, len(logical))
	for key := range logical { keys = append(keys, key) }
	sort.Strings(keys)
	seenPackages := make(map[string]bool)
	var plan Plan
	for _, key := range keys {
		definition, ok := packageCatalog[key]
		if !ok { plan.Unsupported = append(plan.Unsupported, key); continue }
		names, ok := definition.Names[manager]
		if !ok || len(names) == 0 {
			plan.Unsupported = append(plan.Unsupported, definition.Label)
			continue
		}
		plan.Descriptions = append(plan.Descriptions, definition.Label)
		for _, name := range names {
			if !seenPackages[name] { seenPackages[name] = true; plan.Packages = append(plan.Packages, name) }
		}
	}
	sort.Strings(plan.Packages)
	sort.Strings(plan.Unsupported)
	return plan
}

func ResolvePackages(keys []string, manager string) Plan {
	return buildLogicalPlan(keys, manager)
}

func ThemeBuildDependencies(manager string) []string {
	return ResolvePackages([]string{"theme-build"}, manager).Packages
}

func ValidateProfileIDs(ids []string) error {
	allowed := make(map[string]bool, len(profiles))
	for _, item := range profiles { allowed[item.ID] = true }
	seen := make(map[string]bool)
	for _, id := range ids {
		if id == "" || seen[id] { continue }
		seen[id] = true
		if !allowed[id] {
			return fmt.Errorf("unknown development stack %q", id)
		}
	}
	return nil
}
