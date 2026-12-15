package tasks

import (
	"errors"
	"fmt"
	"sort"
	"strings"

	"github.com/icrmahin/LNXForge/internal/apps"
	"github.com/icrmahin/LNXForge/internal/pkgmgr"
	"github.com/icrmahin/LNXForge/internal/system"
	"github.com/icrmahin/LNXForge/internal/toolbox"
)

// Task is a typed operation in the unified five-category catalogue. Actions
// refer to reviewed Go handlers; a catalogue item cannot contain arbitrary shell.
type Task struct {
	ID          string
	Name        string
	Category    string
	Description string
	Flags       string
	MultiSelect bool
	AppID       string
	ProfileID   string
	PackageKeys []string
	Action      string
	AutomationSafe bool
}

type Plan struct {
	Tasks       []Task
	Packages    []string
	Applications []string
	Unsupported []string
	Actions     []string
}

func Catalog(managerKind string, info system.Info) []Task {
	var result []Task

	for _, item := range pkgmgr.Profiles() {
		result = append(result, Task{
			ID: "stack:" + item.ID, Name: item.Name, Category: "Applications Setup",
			Description: item.Description, Flags: "I MP", MultiSelect: true,
			ProfileID: item.ID,
		})
	}

	for _, item := range apps.Catalog() {
		category := "Applications Setup"
		if strings.EqualFold(item.Category, "Gaming") {
			category = "Gaming"
		}
		result = append(result, Task{
			ID: "app:" + item.ID, Name: item.Name, Category: category,
			Description: item.Description, Flags: "FI", MultiSelect: true, AppID: item.ID,
		})
	}

	result = append(result,
		Task{ID: "gaming:runtime", Name: "Gaming runtime dependencies", Category: "Gaming",
			Description: "Wine, Winetricks, GameMode and MangoHud. Game launchers and emulators are separate catalog entries.",
			Flags: "I MP", MultiSelect: true, PackageKeys: []string{"gaming-runtime"}},
		Task{ID: "gaming:vulkan", Name: "Vulkan tools and loader", Category: "Gaming",
			Description: "Install Vulkan loader/inspection utilities where the distribution maps them.",
			Flags: "I MP", MultiSelect: true, PackageKeys: []string{"gaming-launcher-prerequisites"}},

		Task{ID: "security:network", Name: "Authorized network assessment toolkit", Category: "Security",
			Description: "Nmap, Wireshark, tcpdump, DNS utilities, traceroute, whois and netcat. Use only on systems and networks you own or are authorized to assess.",
			Flags: "I MP", MultiSelect: true, PackageKeys: []string{"security-network"}},
		Task{ID: "security:audit-tools", Name: "Host audit tools", Category: "Security",
			Description: "Install Lynis and rkhunter for local security auditing and rootkit checks.",
			Flags: "I MP", MultiSelect: true, PackageKeys: []string{"security-audit"}},
		Task{ID: "security:lynis", Name: "Run Lynis system audit", Category: "Security",
			Description: "Run the local Lynis audit in quick mode. The report may contain system configuration details.",
			Flags: "", MultiSelect: false, Action: "lynis-audit"},
		Task{ID: "security:rkhunter", Name: "Run rkhunter scan", Category: "Security",
			Description: "Run a local rootkit-hunter scan. Review warnings; signature databases and false positives require human review.",
			Flags: "", MultiSelect: false, Action: "rkhunter-scan"},
		Task{ID: "security:firewall-status", Name: "Inspect firewall status", Category: "Security",
			Description: "Show UFW or Firewalld status and active zones without changing firewall rules.",
			Flags: "", MultiSelect: false, Action: "firewall-report"},
		Task{ID: "security:firewall-baseline", Name: "Apply firewall baseline", Category: "Security",
			Description: "Configure default-deny inbound and allow outbound rules, plus SSH/HTTP/HTTPS allowances. This changes host network access; verify all required ports before proceeding.",
			Flags: "I SS", MultiSelect: false, PackageKeys: []string{"firewall-tools"}, Action: "firewall-baseline"},

		Task{ID: "system:update", Name: "Full system package update", Category: "System Setup",
			Description: "Refresh repositories and upgrade installed packages using the native package manager.",
			Flags: "I MP", MultiSelect: false, Action: "system-update"},
		Task{ID: "system:cleanup", Name: "Clean package-manager caches", Category: "System Setup",
			Description: "Clean package download caches only. Does not remove installed packages, logs, user caches or application data.",
			Flags: "I MP", MultiSelect: false, Action: "system-cleanup"},
		Task{ID: "system:virtualization", Name: "QEMU / KVM virtualization", Category: "System Setup",
			Description: "Install QEMU, libvirt, Virtual Machine Manager and firmware, then enable the available libvirt service.",
			Flags: "I MP SS", MultiSelect: false, PackageKeys: []string{"vm-stack"}, Action: "virtualization-configure"},
		Task{ID: "system:fstrim", Name: "Enable weekly SSD TRIM", Category: "System Setup",
			Description: "Enable the systemd fstrim.timer. It does not run an immediate trim operation.",
			Flags: "I MP SS", MultiSelect: false, PackageKeys: []string{"fstrim-utils"}, Action: "fstrim-enable"},
		Task{ID: "system:zram", Name: "Configure compressed RAM swap (zRAM)", Category: "System Setup",
			Description: "Install the systemd zram generator, back up existing config files, configure a zstd zram device at half of RAM, and set conservative VM cache parameters. Reboot required.",
			Flags: "I MP FM SS", MultiSelect: false, PackageKeys: []string{"zram-generator"}, Action: "zram-configure"},
		Task{ID: "system:multimedia", Name: "Multimedia codecs", Category: "System Setup",
			Description: "Install distribution-mapped FFmpeg and GStreamer codec packages. Some proprietary codecs may require additional repositories or licences.",
			Flags: "I MP", MultiSelect: true, PackageKeys: []string{"multimedia-codecs"}},
		Task{ID: "system:pipewire", Name: "PipeWire audio stack", Category: "System Setup",
			Description: "Install PipeWire, WirePlumber and the distribution's PulseAudio compatibility package. Does not replace or disable an existing audio server automatically.",
			Flags: "I MP", MultiSelect: true, PackageKeys: []string{"pipewire-audio"}},
		Task{ID: "system:timeshift", Name: "Timeshift snapshot utility", Category: "System Setup",
			Description: "Install Timeshift where the detected distribution provides a mapped package. Snapshot scheduling and restore operations remain user-controlled.",
			Flags: "I MP", MultiSelect: true, PackageKeys: []string{"timeshift"}},
		Task{ID: "system:hardware", Name: "Hardware diagnostics", Category: "System Setup",
			Description: "Inspect CPU, memory, storage, PCI/USB devices and available sensor tools.",
			Flags: "", MultiSelect: false, PackageKeys: []string{"hardware-utils"}, Action: "hardware-report"},

		Task{ID: "utility:printer", Name: "CUPS printer support", Category: "Utilities",
			Description: "Install CUPS and printer configuration utilities, then enable the CUPS service on supported systemd distributions.",
			Flags: "I MP SS", MultiSelect: false, PackageKeys: []string{"printer-stack"}, Action: "printer-enable"},
		Task{ID: "utility:bluetooth", Name: "Bluetooth stack", Category: "Utilities",
			Description: "Install BlueZ and enable the Bluetooth service on supported systemd distributions.",
			Flags: "I MP SS", MultiSelect: false, PackageKeys: []string{"bluetooth-stack"}, Action: "bluetooth-enable"},
		Task{ID: "utility:bluetooth-status", Name: "Inspect Bluetooth devices", Category: "Utilities",
			Description: "Show local adapter state and paired/discovered devices without pairing or connecting.",
			Flags: "", MultiSelect: false, Action: "bluetooth-report"},
		Task{ID: "utility:wifi-status", Name: "Inspect Wi-Fi and NetworkManager", Category: "Utilities",
			Description: "Show NetworkManager radio and device status without scanning or changing connections.",
			Flags: "", MultiSelect: false, Action: "wifi-report"},
		Task{ID: "utility:monitors", Name: "Inspect display and monitor layout", Category: "Utilities",
			Description: "Use the installed X11, Wayland, Hyprland or KDE display utility to report connected displays and modes.",
			Flags: "", MultiSelect: false, Action: "monitor-report"},
		Task{ID: "utility:services", Name: "Inspect services", Category: "Utilities",
			Description: "List failed and running services using the detected service manager. Read-only.",
			Flags: "", MultiSelect: false, Action: "services-report"},
		Task{ID: "utility:ssh", Name: "Inspect SSH client configuration", Category: "Utilities",
			Description: "Show OpenSSH client version, host aliases and public-key filenames. Private key contents are never displayed.",
			Flags: "", MultiSelect: false, PackageKeys: []string{"ssh-utils"}, Action: "ssh-report"},
		Task{ID: "utility:monitor-tools", Name: "Install monitor tools", Category: "Utilities",
			Description: "Install the distribution-mapped XRandR display inspection utility.",
			Flags: "I MP", MultiSelect: true, PackageKeys: []string{"monitor-tools"}},
	)


	// Explicit whitelist: configuration automation cannot invoke system updates,
	// cleanup, firewall, service, virtualization, or system-file modification tasks.
	for index := range result {
		id := result[index].ID
		if strings.HasPrefix(id, "stack:") || strings.HasPrefix(id, "app:") {
			result[index].AutomationSafe = true
			continue
		}
		switch id {
		case "gaming:runtime", "gaming:vulkan", "security:network", "security:audit-tools",
			"security:lynis", "security:rkhunter", "security:firewall-status",
			"system:multimedia", "system:pipewire", "system:timeshift", "system:hardware",
			"utility:bluetooth-status", "utility:wifi-status", "utility:monitors",
			"utility:services", "utility:ssh", "utility:monitor-tools":
			result[index].AutomationSafe = true
		}
	}

	// A distro-specific package task remains visible but its package mapping is
	// reported as unsupported by BuildPlan instead of guessing another distro's name.
	_ = managerKind
	_ = info
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Category == result[j].Category {
			return strings.ToLower(result[i].Name) < strings.ToLower(result[j].Name)
		}
		order := map[string]int{
			"Applications Setup": 0, "Gaming": 1, "Security": 2,
			"System Setup": 3, "Utilities": 4,
		}
		return order[result[i].Category] < order[result[j].Category]
	})
	return result
}

func Search(items []Task, query string) []Task {
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return append([]Task(nil), items...)
	}
	var result []Task
	for _, item := range items {
		haystack := strings.ToLower(item.Name + " " + item.Category + " " + item.Description + " " + item.ID)
		if strings.Contains(haystack, query) {
			result = append(result, item)
		}
	}
	return result
}

func Find(items []Task, idOrName string) (Task, bool) {
	needle := strings.ToLower(strings.TrimSpace(idOrName))
	for _, item := range items {
		if strings.ToLower(item.ID) == needle || strings.ToLower(item.Name) == needle {
			return item, true
		}
	}
	return Task{}, false
}

func BuildPlan(items []Task, selectedIDs []string, manager string) (Plan, error) {
	byID := make(map[string]Task, len(items))
	for _, item := range items {
		byID[item.ID] = item
	}
	seenTasks := make(map[string]bool)
	var result Plan
	var packageKeys, profileIDs []string
	for _, id := range selectedIDs {
		if seenTasks[id] {
			continue
		}
		seenTasks[id] = true
		item, ok := byID[id]
		if !ok {
			return Plan{}, fmt.Errorf("unknown task %q", id)
		}
		copyItem := item
		copyItem.PackageKeys = append([]string(nil), item.PackageKeys...)
		result.Tasks = append(result.Tasks, copyItem)
		if item.AppID != "" {
			result.Applications = append(result.Applications, item.AppID)
		}
		if item.ProfileID != "" {
			profileIDs = append(profileIDs, item.ProfileID)
		}
		packageKeys = append(packageKeys, item.PackageKeys...)
		if item.Action != "" {
			result.Actions = append(result.Actions, item.Action)
		}
	}
	if len(result.Tasks) == 0 {
		return Plan{}, errors.New("select at least one task")
	}
	if err := ValidateMultiSelection(result); err != nil {
		return Plan{}, err
	}

	packagePlan := pkgmgr.ResolvePackages(packageKeys, manager)
	profilePlan := pkgmgr.BuildPlan(profileIDs, manager)
	result.Packages = uniqueSorted(append(packagePlan.Packages, profilePlan.Packages...))
	result.Unsupported = uniqueSorted(append(packagePlan.Unsupported, profilePlan.Unsupported...))
	result.Applications = uniqueSorted(result.Applications)
	return result, nil
}

func Preview(plan Plan, manager pkgmgr.Manager) string {
	var output strings.Builder
	fmt.Fprintln(&output, "LNXForge · Task installation preview")
	fmt.Fprintf(&output, "Selected tasks: %d\n", len(plan.Tasks))
	for _, item := range plan.Tasks {
		fmt.Fprintf(&output, "\n[%s] %s\n", item.Category, item.Name)
		fmt.Fprintf(&output, "  %s\n", item.Description)
		if item.Flags != "" {
			fmt.Fprintf(&output, "  Impact flags: %s\n", item.Flags)
		}
	}
	if len(plan.Packages) > 0 {
		fmt.Fprintf(&output, "\nNative packages (%s):\n  %s\n", manager.Kind, strings.Join(plan.Packages, ", "))
		fmt.Fprintf(&output, "Native command preview:\n  %s\n", manager.InstallPreview(plan.Packages))
	}
	if len(plan.Applications) > 0 {
		fmt.Fprintf(&output, "\nPer-user Flathub applications:\n")
		for _, id := range plan.Applications {
			fmt.Fprintf(&output, "  %s\n", id)
		}
	}
	if len(plan.Actions) > 0 {
		fmt.Fprintf(&output, "\nAdditional operations:\n")
		for _, action := range plan.Actions {
			fmt.Fprintf(&output, "  %s\n", action)
		}
	}
	if len(plan.Unsupported) > 0 {
		fmt.Fprintf(&output, "\nUnsupported package mappings for %s:\n  %s\n", manager.Kind, strings.Join(plan.Unsupported, ", "))
	}
	return output.String()
}

func Execute(plan Plan, manager pkgmgr.Manager, info system.Info) error {
	if len(plan.Packages) > 0 {
		if err := manager.Install(plan.Packages); err != nil {
			return fmt.Errorf("installing native package plan: %w", err)
		}
	}
	if len(plan.Applications) > 0 {
		if err := apps.Install(plan.Applications, manager); err != nil {
			return fmt.Errorf("installing Flatpak application plan: %w", err)
		}
	}
	for _, action := range plan.Actions {
		if err := toolbox.RunAction(action, manager, info); err != nil {
			return fmt.Errorf("running task action %s: %w", action, err)
		}
	}
	return nil
}


func ValidateAutomation(plan Plan) error {
	for _, item := range plan.Tasks {
		if !item.AutomationSafe {
			return fmt.Errorf("task %q requires interactive review and cannot run with skip_confirmation", item.Name)
		}
	}
	return nil
}

func ValidateMultiSelection(plan Plan) error {
	if len(plan.Tasks) <= 1 {
		return nil
	}
	for _, item := range plan.Tasks {
		if !item.MultiSelect {
			return fmt.Errorf("task %q is single-select and cannot be combined with other tasks", item.Name)
		}
	}
	return nil
}

func TaskIDs(items []Task) []string {
	result := make([]string, 0, len(items))
	for _, item := range items {
		result = append(result, item.ID)
	}
	return result
}

func uniqueSorted(values []string) []string {
	seen := make(map[string]bool, len(values))
	var result []string
	for _, value := range values {
		if value != "" && !seen[value] {
			seen[value] = true
			result = append(result, value)
		}
	}
	sort.Strings(result)
	return result
}
