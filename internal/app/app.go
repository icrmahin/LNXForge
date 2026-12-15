package app

import (
	"bufio"
	"errors"
	"os"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"

	"github.com/icrmahin/LNXForge/internal/apps"
	"github.com/icrmahin/LNXForge/internal/config"
	"github.com/icrmahin/LNXForge/internal/tasks"
	"github.com/icrmahin/LNXForge/internal/debloat"
	"github.com/icrmahin/LNXForge/internal/pkgmgr"
	"github.com/icrmahin/LNXForge/internal/profile"
	"github.com/icrmahin/LNXForge/internal/sdk"
	"github.com/icrmahin/LNXForge/internal/system"
	"github.com/icrmahin/LNXForge/internal/themes"
	"github.com/icrmahin/LNXForge/internal/tui"
	"github.com/icrmahin/LNXForge/internal/workstation"
	"github.com/icrmahin/LNXForge/internal/toolbox"
)

func Run(version string, args []string) int {
	options, remaining, err := parseGlobalOptions(args)
	if err != nil {
		fmt.Fprintf(os.Stderr, "LNXForge: %v\n", err)
		return 2
	}

	info := system.Detect()
	manager := pkgmgr.New(info.PackageManager, info.PackageManagerPath)

	if options.configPath != "" {
		raw, readErr := os.ReadFile(options.configPath)
		if readErr != nil {
			fmt.Fprintf(os.Stderr, "LNXForge: reading config %s: %v\n", options.configPath, readErr)
			return 1
		}
		parsed, parseErr := config.Parse(string(raw))
		if parseErr != nil {
			fmt.Fprintf(os.Stderr, "LNXForge: parsing config: %v\n", parseErr)
			return 1
		}
		options.skipConfirmation = options.skipConfirmation || parsed.SkipConfirmation
		options.sizeBypass = options.sizeBypass || parsed.SizeBypass
		if len(parsed.AutoExecute) > 0 {
			if err := runConfiguredTasks(parsed.AutoExecute, options.skipConfirmation, manager, info); err != nil {
				fmt.Fprintf(os.Stderr, "LNXForge: configured tasks stopped: %v\n", err)
				return 1
			}
		}
	}

	if len(remaining) == 0 {
		if err := tui.RunWithOptions(version, info, manager, "home", tui.Options{SizeBypass: options.sizeBypass}); err != nil {
			fmt.Fprintf(os.Stderr, "LNXForge: %v\n\n", err)
			printHelp()
			return 1
		}
		return 0
	}

	switch remaining[0] {
	case "help", "--help", "-h":
		printHelp()
		return 0
	case "version", "--version", "-v":
		fmt.Printf("LNXForge %s\n", version)
		return 0
	case "system", "info":
		printSystem(info)
		return 0
	case "doctor", "check":
		printDoctor(info, manager)
		return 0
	case "setup":
		if err := tui.RunWithOptions(version, info, manager, "setup", tui.Options{SizeBypass: options.sizeBypass}); err != nil {
			fmt.Fprintf(os.Stderr, "LNXForge: %v\n", err)
			return 1
		}
		return 0
	case "update", "upgrade":
		return runUpdate(manager)
	case "uninstall", "delete":
		return runUninstall(remaining[1:])
	case "apps", "software":
		return runApps(remaining[1:], manager)
	case "themes", "theme":
		return runThemes(remaining[1:], info, manager)
	case "profile", "profiles":
		return runProfiles(remaining[1:], manager, info)
	case "debloat", "cleanup":
		return runDebloat(remaining[1:], manager)
	case "sdk":
		return runSDK(remaining[1:])
	case "vm", "virtualization":
		return runVM(remaining[1:], manager)
	case "security":
		return runSecurity(remaining[1:], manager)
	case "hardware":
		return runHardware(remaining[1:], manager)
	case "desktop":
		return runDesktop(remaining[1:], info, manager)
	case "devtools":
		return runDevtools(remaining[1:], manager)
	case "tasks":
		return runTasks(remaining[1:], options.skipConfirmation, manager, info)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", remaining[0])
		printHelp()
		return 2
	}
}

type globalOptions struct {
	configPath       string
	skipConfirmation bool
	sizeBypass       bool
}

func parseGlobalOptions(args []string) (globalOptions, []string, error) {
	var options globalOptions
	var remaining []string
	for index := 0; index < len(args); index++ {
		arg := args[index]
		switch {
		case arg == "--skip-confirmation" || arg == "-y":
			options.skipConfirmation = true
		case arg == "--size-bypass" || arg == "-s":
			options.sizeBypass = true
		case arg == "--config" || arg == "-c":
			if index+1 >= len(args) {
				return options, nil, errors.New("--config requires a file path")
			}
			index++
			options.configPath = args[index]
		case strings.HasPrefix(arg, "--config="):
			options.configPath = strings.TrimPrefix(arg, "--config=")
		case strings.HasPrefix(arg, "-c="):
			options.configPath = strings.TrimPrefix(arg, "-c=")
			if options.configPath == "" {
				return options, nil, errors.New("-c requires a file path")
			}
			if options.configPath == "" {
				return options, nil, errors.New("--config requires a file path")
			}
		default:
			remaining = append(remaining, arg)
		}
	}
	return options, remaining, nil
}

func runConfiguredTasks(names []string, skipConfirmation bool, manager pkgmgr.Manager, info system.Info) error {
	catalog := tasks.Catalog(manager.Kind, info)
	var selected []string
	for _, name := range names {
		item, ok := tasks.Find(catalog, name)
		if !ok {
			fmt.Fprintf(os.Stderr, "LNXForge: config task %q was not found and was skipped\n", name)
			continue
		}
		selected = append(selected, item.ID)
	}
	if len(selected) == 0 {
		return errors.New("auto_execute contained no known task names")
	}
	plan, err := tasks.BuildPlan(catalog, selected, manager.Kind)
	if err != nil {
		return err
	}
	if skipConfirmation {
		if err := tasks.ValidateAutomation(plan); err != nil {
			return err
		}
	} else {
		fmt.Print(tasks.Preview(plan, manager))
		if !confirm("Execute the configured task selection? [y/N] ") {
			fmt.Println("Cancelled.")
			return nil
		}
	}
	return tasks.Execute(plan, manager, info)
}

func runTasks(args []string, skipConfirmation bool, manager pkgmgr.Manager, info system.Info) int {
	catalog := tasks.Catalog(manager.Kind, info)
	if len(args) == 0 || args[0] == "list" {
		categoryFilter := ""
		if len(args) > 1 {
			categoryFilter = strings.ToLower(strings.Join(args[1:], " "))
		}
		for _, item := range catalog {
			if categoryFilter != "" && !strings.Contains(strings.ToLower(item.Category), categoryFilter) {
				continue
			}
			fmt.Printf("%-18s %-18s %s\n", item.ID, item.Category, item.Name)
		}
		fmt.Printf("\nTotal tasks: %d\n", len(catalog))
		return 0
	}
	switch args[0] {
	case "search":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: lnx tasks search <query>")
			return 2
		}
		matches := tasks.Search(catalog, strings.Join(args[1:], " "))
		for _, item := range matches {
			fmt.Printf("%-18s %-18s %s\n  %s\n", item.ID, item.Category, item.Name, item.Description)
		}
		fmt.Printf("\nMatches: %d\n", len(matches))
		return 0
	case "preview", "run":
		if len(args) < 2 {
			fmt.Fprintf(os.Stderr, "Usage: lnx tasks %s <task-id> [task-id ...]\n", args[0])
			return 2
		}
		plan, err := tasks.BuildPlan(catalog, args[1:], manager.Kind)
		if err != nil {
			fmt.Fprintf(os.Stderr, "LNXForge: %v\n", err)
			return 2
		}
		fmt.Print(tasks.Preview(plan, manager))
		if args[0] == "preview" {
			return 0
		}
		if skipConfirmation {
			if err := tasks.ValidateAutomation(plan); err != nil {
				fmt.Fprintf(os.Stderr, "LNXForge: %v\n", err)
				return 2
			}
		} else if !confirm("Run these tasks? [y/N] ") {
			fmt.Println("Cancelled.")
			return 0
		}
		if err := tasks.Execute(plan, manager, info); err != nil {
			fmt.Fprintf(os.Stderr, "LNXForge: task execution failed: %v\n", err)
			return 1
		}
		fmt.Println("Task execution completed.")
		return 0
	default:
		fmt.Fprintln(os.Stderr, "Usage: lnx tasks list|search <query>|preview <ID...>|run <ID...>")
		return 2
	}
}

func printHelp() {
	fmt.Println(`LNXForge — Linux workstation and developer environment manager

Usage:
  lnxforge                         Open the interactive control center
  lnxforge setup                   Open guided developer setup
  lnxforge system                  Show detected distribution, desktop and shell
  lnxforge doctor                  Run environment diagnostics
  lnxforge update                  Preview and confirm a native system update
  lnxforge uninstall [--yes]      Remove LNXForge and its lnx alias
  lnxforge delete [--yes]         Alias for uninstall
  lnx uninstall [--yes]           Same command through the short alias
  lnxforge apps list               Browse the application catalog
  lnxforge apps installed          List installed Flatpak applications
  lnxforge apps install <ID...>    Install catalog applications
  lnxforge apps install-all       Install every catalog application
  lnxforge apps remove <ID...>     Remove selected Flatpak applications
  lnxforge themes list             Show optional appearance packs
  lnxforge themes install <ID>     Install and apply a GTK theme pack
  lnxforge themes apply <ID>      Apply an already-installed theme
  lnxforge profile save <NAME>     Save a workstation manifest
  lnxforge profile list            List saved workstation profiles
  lnxforge profile show <NAME>    Inspect a saved profile
  lnxforge profile apply <NAME>   Preview and apply a saved profile
  lnxforge profile delete <NAME>  Delete a saved profile
  lnxforge profile export <NAME> <FILE>
  lnxforge profile import <FILE>
  lnxforge debloat scan            Scan removable packages and Flatpaks
  lnxforge debloat remove ...      Remove only reviewed scan candidates
  lnxforge sdk doctor              Check Flutter and Android SDKs
  lnxforge sdk flutter install     Install or update Flutter stable
  lnxforge sdk android install     Install Google Android CLI and SDK
  lnxforge sdk android update      Update Android SDK packages
  lnxforge sdk emulator create [PROFILE]
  lnxforge sdk emulator list
  lnxforge sdk emulator start <NAME>
  lnxforge vm setup                Install and configure QEMU / KVM / libvirt
  lnxforge vm doctor               Check virtualization support
  lnxforge security install        Install the authorized security-lab toolkit
  lnxforge hardware check          Inspect CPU, memory, storage, PCI and USB
  lnxforge hardware install-tools  Install optional hardware diagnostics
  lnxforge desktop status          Show desktop customization support
  lnxforge desktop install-tools   Install GNOME Tweaks and Extension Manager
  lnxforge desktop themes ...      Manage GTK theme packs
  lnxforge devtools list           List developer utilities
  lnxforge devtools install NAME   Install pnpm, Bun, OpenCode CLI/Desktop, Hex, Helix or GitHub CLI
  lnxforge devtools install-all    Install the complete developer utility set
  lnxforge tasks list              List the unified five-category task catalog
  lnxforge tasks search <QUERY>    Search task names and descriptions
  lnxforge tasks preview <ID...>   Preview a task plan
  lnxforge tasks run <ID...>       Run reviewed task IDs
  lnxforge --config <FILE>         Run configured tasks, then open the TUI
  --skip-confirmation / -y         Skip confirmation only for automation-safe tasks
  --size-bypass / -s               Bypass the minimum terminal-size check
  lnxforge version                 Print version
  lnxforge help                    Show this help

Package-manager adapters: APT, DNF, Pacman, Zypper, Alpine APK, Void XBPS and Solus eopkg.
Desktop customization is capability-gated; package and SDK management work independently
from GNOME or any particular shell.`)
}

func printSystem(info system.Info) {
	fmt.Println("LNXForge · System overview")
	fmt.Println(strings.Repeat("─", 48))
	fmt.Printf("Distribution     %s\n", info.PrettyName)
	fmt.Printf("Distribution ID  %s\n", valueOrUnknown(info.ID))
	fmt.Printf("Version          %s\n", valueOrUnknown(info.VersionID))
	fmt.Printf("Architecture     %s\n", info.Architecture)
	fmt.Printf("Kernel           %s\n", info.Kernel)
	fmt.Printf("Desktop          %s\n", info.Desktop)
	fmt.Printf("Session          %s\n", info.SessionType)
	fmt.Printf("Shell            %s\n", info.Shell)
	fmt.Printf("Package manager  %s\n", info.PackageManager)
}

func printDoctor(info system.Info, manager pkgmgr.Manager) {
	fmt.Println("LNXForge · Diagnostics")
	fmt.Println(strings.Repeat("─", 48))
	check("Linux host", true, info.PrettyName)
	check("Supported package manager", manager.Available(), manager.Kind)
	_, sttyErr := exec.LookPath("stty")
	check("Terminal controls (stty)", sttyErr == nil, "required for interactive keyboard navigation")
	_, sudoErr := exec.LookPath("sudo")
	_, doasErr := exec.LookPath("doas")
	check("Privilege escalation", os.Geteuid() == 0 || sudoErr == nil || doasErr == nil, "sudo or doas is needed for system package changes")
	_, flatpakErr := exec.LookPath("flatpak")
	fmt.Printf("[%s] %-28s %s\n", status(flatpakErr == nil), "Flatpak", optionalMessage(flatpakErr, "available", "not installed"))
	_, gsettingsErr := exec.LookPath("gsettings")
	fmt.Printf("[%s] %-28s %s\n", status(gsettingsErr == nil), "Desktop settings", optionalMessage(gsettingsErr, "gsettings available", "desktop-specific settings unavailable"))
	fmt.Printf("[INFO] %-28s %s (optional)\n", "Desktop environment", info.Desktop)
	check("Shell", info.Shell != "Unknown", info.Shell)
	if !manager.Available() { fmt.Println("\nThis distribution does not yet have a LNXForge package-manager adapter.") }
}

func runUpdate(manager pkgmgr.Manager) int {
	if !manager.Available() {
		fmt.Fprintln(os.Stderr, "No supported package manager detected. Supported: APT, DNF, Pacman, Zypper.")
		return 1
	}
	fmt.Println("LNXForge · System update")
	fmt.Println("This runs the native system package upgrade command:")
	fmt.Println("  " + manager.UpdatePreview())
	if !confirm("Continue? [y/N] ") { fmt.Println("Cancelled."); return 0 }
	if err := manager.Update(); err != nil {
		fmt.Fprintf(os.Stderr, "Update failed: %v\n", err)
		return 1
	}
	fmt.Println("System update completed.")
	return 0
}

func runApps(args []string, manager pkgmgr.Manager) int {
	if len(args) == 0 || args[0] == "list" {
		fmt.Println("LNXForge · Application catalog (Flathub)")
		for _, app := range apps.Catalog() { fmt.Printf("  %-17s %-25s %s\n", app.Category, app.Name, app.ID) }
		fmt.Println("\nInstall: lnxforge apps install <application-id> [application-id ...]")
		return 0
	}
	switch args[0] {
	case "installed":
		installed, err := apps.Installed()
		if err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		if len(installed) == 0 { fmt.Println("No installed Flatpak applications found."); return 0 }
		for _, app := range installed { fmt.Printf("  %-35s %s\n", app.ID, app.Name) }
		return 0
	case "install-all", "all":
		ids := make([]string, 0, len(apps.Catalog()))
		for _, item := range apps.Catalog() { ids = append(ids, item.ID) }
		fmt.Println("Applications selected:")
		for _, item := range apps.Catalog() { fmt.Printf("  - %-22s %s\n", item.Name, item.ID) }
		fmt.Printf("\nTotal: %d applications (per-user Flathub install).\n", len(ids))
		if !confirm("Continue? [y/N] ") { fmt.Println("Cancelled."); return 0 }
		if err := apps.Install(ids, manager); err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		fmt.Println("All catalog applications installed.")
		return 0
	case "install":
		ids := args[1:]
		if len(ids) == 0 { fmt.Fprintln(os.Stderr, "Provide one or more catalog application IDs. Run 'lnxforge apps list'."); return 2 }
		fmt.Println("The following Flatpak applications will be installed:")
		for _, id := range ids { fmt.Println("  ·", id) }
		fmt.Println("Remote: Flathub (user installation)")
		if !confirm("Continue? [y/N] ") { fmt.Println("Cancelled."); return 0 }
		if err := apps.Install(ids, manager); err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		return 0
	case "remove", "uninstall":
		ids := args[1:]
		if len(ids) == 0 { fmt.Fprintln(os.Stderr, "Provide one or more installed Flatpak application IDs."); return 2 }
		fmt.Println("The following Flatpak applications will be uninstalled (application data is retained):")
		for _, id := range ids { fmt.Println("  ·", id) }
		if !confirm("Continue? [y/N] ") { fmt.Println("Cancelled."); return 0 }
		if err := apps.Remove(ids); err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		return 0
	default:
		fmt.Fprintf(os.Stderr, "Unknown apps command %q. Use apps list|installed|install|remove.\n", args[0])
		return 2
	}
}

func runThemes(args []string, info system.Info, manager pkgmgr.Manager) int {
	if len(args) == 0 || args[0] == "list" {
		fmt.Println("LNXForge · Optional GTK appearance packs")
		for _, theme := range themes.Catalog() {
			fmt.Printf("  %-10s %-22s %s\n", theme.ID, theme.Style, theme.Name)
			fmt.Printf("             %s\n", theme.Description)
		}
		fmt.Println("\nNote: These are GTK themes, not complete desktop-shell replacements.")
		return 0
	}
	if len(args) < 2 { fmt.Fprintln(os.Stderr, "Usage: lnxforge themes install|apply <yaru|whitesur|fluent>"); return 2 }
	switch args[0] {
	case "install":
		fmt.Printf("Theme: %s\nDesktop: %s\n", args[1], info.Desktop)
		fmt.Println("This may download an upstream theme source archive and run its installer as your user.")
		if !confirm("Install and apply this theme? [y/N] ") { fmt.Println("Cancelled."); return 0 }
		if err := themes.Install(args[1], info, manager); err != nil { fmt.Fprintf(os.Stderr, "Theme installation failed: %v\n", err); return 1 }
		fmt.Println("Theme installed and applied where supported. Some GTK applications may need to be restarted.")
		return 0
	case "apply":
		if !confirm("Apply this already-installed GTK theme? [y/N] ") { fmt.Println("Cancelled."); return 0 }
		if err := themes.Apply(args[1], info); err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		return 0
	default:
		fmt.Fprintf(os.Stderr, "Unknown themes command %q. Use themes list|install|apply.\n", args[0])
		return 2
	}
}

func runProfiles(args []string, manager pkgmgr.Manager, info system.Info) int {
	if len(args) == 0 || args[0] == "list" {
		items, err := profile.List()
		if err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		if len(items) == 0 { fmt.Println("No workstation profiles saved yet."); return 0 }
		for _, item := range items { fmt.Printf("  %-24s %d stack(s), %d app(s)\n", item.Name, len(item.Stacks), len(item.Applications)) }
		return 0
	}
	switch args[0] {
	case "save":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "Usage: lnxforge profile save <name> [--stacks=a,b] [--apps=id,id] [--theme=yaru|whitesur|fluent] [--shell=bash|zsh|fish] [--flutter] [--android]")
			return 2
		}
		manifest := profile.Manifest{Name: args[1]}
		for _, option := range args[2:] {
			switch {
			case strings.HasPrefix(option, "--stacks="): manifest.Stacks = splitCSV(strings.TrimPrefix(option, "--stacks="))
			case strings.HasPrefix(option, "--apps="): manifest.Applications = splitCSV(strings.TrimPrefix(option, "--apps="))
			case strings.HasPrefix(option, "--theme="): manifest.Theme = strings.TrimPrefix(option, "--theme=")
			case strings.HasPrefix(option, "--shell="): manifest.Shell = strings.TrimPrefix(option, "--shell=")
			case option == "--flutter": manifest.Flutter = true
			case option == "--android": manifest.Android = true
			default: fmt.Fprintf(os.Stderr, "Unknown profile option: %s\n", option); return 2
			}
		}
		if err := profile.Save(manifest); err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		fmt.Printf("Saved workstation profile %q.\n", manifest.Name)
		return 0
	case "show":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "Usage: lnxforge profile show <name>"); return 2 }
		manifest, err := profile.Load(args[1])
		if err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		printJSON(manifest)
		return 0
	case "delete":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "Usage: lnxforge profile delete <name>"); return 2 }
		if !confirm("Delete profile " + args[1] + "? [y/N] ") { fmt.Println("Cancelled."); return 0 }
		if err := profile.Delete(args[1]); err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		fmt.Println("Profile deleted.")
		return 0
	case "export":
		if len(args) < 3 { fmt.Fprintln(os.Stderr, "Usage: lnxforge profile export <name> <file>"); return 2 }
		if err := profile.Export(args[1], args[2]); err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		fmt.Println("Profile exported to", args[2])
		return 0
	case "import":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "Usage: lnxforge profile import <file>"); return 2 }
		if err := profile.Import(args[1]); err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		fmt.Println("Profile imported.")
		return 0
	case "apply":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "Usage: lnxforge profile apply <name>"); return 2 }
		manifest, err := profile.Load(args[1])
		if err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		return applyProfile(manifest, manager, info)
	default:
		fmt.Fprintf(os.Stderr, "Unknown profile command %q. Use profile list|save|show|apply|delete|export|import.\n", args[0])
		return 2
	}
}

func applyProfile(manifest profile.Manifest, manager pkgmgr.Manager, info system.Info) int {
	plan, err := workstation.PrepareProfile(manifest, manager, info)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Profile preflight failed: %v\n", err)
		return 1
	}
	fmt.Printf("LNXForge · Workstation profile review\n")
	fmt.Printf("Profile: %s\n", manifest.Name)
	fmt.Printf("Stacks: %s\n", strings.Join(manifest.Stacks, ", "))
	fmt.Printf("Packages: %s\n", strings.Join(plan.Packages.Packages, ", "))
	fmt.Printf("Applications: %s\n", strings.Join(plan.Applications, ", "))
	fmt.Printf("Theme: %s · Shell preference: %s\n", valueOrUnknown(plan.Theme), valueOrUnknown(plan.Shell))
	fmt.Printf("Flutter SDK: %t · Android SDK: %t\n", plan.Flutter, plan.Android)
	for _, note := range plan.Notes { fmt.Printf("Note: %s\n", note) }
	if len(plan.Packages.Unsupported) > 0 {
		fmt.Printf("Unavailable package mappings: %s\n", strings.Join(plan.Packages.Unsupported, ", "))
	}
	fmt.Println("\nProfile actions run sequentially. If a later action fails, earlier installations are not rolled back.")
	if !confirm("Apply this workstation profile? [y/N] ") { fmt.Println("Cancelled."); return 0 }
	if err := workstation.ApplyProfile(manifest, manager, info); err != nil {
		fmt.Fprintf(os.Stderr, "Profile application stopped: %v\n", err)
		return 1
	}
	fmt.Println("Profile application completed.")
	return 0
}

func runDebloat(args []string, manager pkgmgr.Manager) int {
	if len(args) == 0 || args[0] == "scan" {
		items, err := debloat.Scan(manager)
		if err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		systemCount, flatpakCount := 0, 0
		fmt.Println("LNXForge · Cleanup candidates (nothing has been removed)")
		for _, item := range items {
			fmt.Printf("  %-8s %-35s %s\n", item.Source, item.Name, item.Reason)
			if item.Source == "system" { systemCount++ } else { flatpakCount++ }
		}
		if len(items) == 0 { fmt.Println("No cleanup candidates found.") }
		fmt.Printf("\nSystem orphan candidates: %d · Installed Flatpak apps for manual review: %d\n", systemCount, flatpakCount)
		fmt.Println("To remove, pass only reviewed names:")
		fmt.Println("  lnxforge debloat remove --system=pkg1,pkg2 --flatpak=app.id")
		return 0
	}
	if args[0] == "remove" {
		var requested []debloat.Candidate
		for _, option := range args[1:] {
			switch {
			case strings.HasPrefix(option, "--system="):
				for _, name := range splitCSV(strings.TrimPrefix(option, "--system=")) { requested = append(requested, debloat.Candidate{Name: name, Source: "system"}) }
			case strings.HasPrefix(option, "--flatpak="):
				for _, name := range splitCSV(strings.TrimPrefix(option, "--flatpak=")) { requested = append(requested, debloat.Candidate{Name: name, Source: "flatpak"}) }
			default: fmt.Fprintf(os.Stderr, "Unknown removal option: %s\n", option); return 2
			}
		}
		if len(requested) == 0 { fmt.Fprintln(os.Stderr, "Select explicit candidates using --system= and/or --flatpak=."); return 2 }
		current, err := debloat.Scan(manager)
		if err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		allowed := make(map[string]bool)
		for _, item := range current { allowed[item.Source+":"+item.Name] = true }
		for _, item := range requested {
			if !allowed[item.Source+":"+item.Name] {
				fmt.Fprintf(os.Stderr, "%q is not a current %s cleanup candidate; run 'lnxforge debloat scan'.\n", item.Name, item.Source)
				return 1
			}
			fmt.Printf("  %-8s %s\n", item.Source, item.Name)
		}
		var systemPackages, flatpakIDs []string
		for _, item := range requested {
			if item.Source == "system" { systemPackages = append(systemPackages, item.Name) }
			if item.Source == "flatpak" { flatpakIDs = append(flatpakIDs, item.Name) }
		}
		if len(systemPackages) > 0 {
			fmt.Println("\nNative package-manager removal simulation:")
			preview, previewErr := manager.PreviewRemove(systemPackages)
			if previewErr != nil {
				fmt.Fprintf(os.Stderr, "Could not safely preview package removal: %v\n", previewErr)
				return 1
			}
			fmt.Println(preview)
		}
		if len(flatpakIDs) > 0 {
			fmt.Println("\nFlatpak applications selected (their app data is retained):")
			for _, id := range flatpakIDs { fmt.Printf("  · %s\n", id) }
		}
		fmt.Println("\nOnly the reviewed selection will be requested. Review the native transaction above.")
		if !confirm("Remove selected candidates? [y/N] ") { fmt.Println("Cancelled."); return 0 }
		if err := debloat.Remove(manager, requested); err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		fmt.Println("Selected cleanup completed.")
		return 0
	}
	fmt.Fprintln(os.Stderr, "Usage: lnxforge debloat scan | debloat remove --system=pkg1,pkg2 --flatpak=app.id")
	return 2
}

func runSDK(args []string) int {
	if len(args) == 0 || args[0] == "doctor" { sdk.Doctor(); return 0 }
	switch args[0] {
	case "flutter":
		action := "install"
		if len(args) > 1 { action = args[1] }
		switch action {
		case "install", "update":
			fmt.Println("Flutter stable will be downloaded from Google's official release manifest, checksum-verified, and installed per-user.")
			if !confirm("Continue? [y/N] ") { fmt.Println("Cancelled."); return 0 }
			if err := sdk.InstallFlutter(); err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
			return 0
		default: fmt.Fprintln(os.Stderr, "Usage: lnxforge sdk flutter install|update"); return 2
		}
	case "android":
		action := "install"
		if len(args) > 1 { action = args[1] }
		switch action {
		case "install":
			fmt.Printf("Google Android CLI + Android SDK will be installed per-user.\nSDK path: %s\nAPI: %s · Build tools: %s\n", sdk.AndroidSDKPath(), sdk.AndroidAPI, sdk.AndroidBuildTools)
			if !confirm("Continue? [y/N] ") { fmt.Println("Cancelled."); return 0 }
			if err := sdk.InstallAndroid(); err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
			return 0
		case "update":
			if !confirm("Update installed Android SDK packages? [y/N] ") { fmt.Println("Cancelled."); return 0 }
			if err := sdk.UpdateAndroid(); err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
			return 0
		default: fmt.Fprintln(os.Stderr, "Usage: lnxforge sdk android install|update"); return 2
		}
	case "emulator":
		action := "list"
		if len(args) > 1 { action = args[1] }
		switch action {
		case "create":
			profileName := "medium_phone"
			if len(args) > 2 { profileName = args[2] }
			if !confirm("Create Android virtual device " + profileName + "? [y/N] ") { fmt.Println("Cancelled."); return 0 }
			if err := sdk.CreateEmulator(profileName); err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
			return 0
		case "list":
			if err := sdk.ListEmulators(); err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
			return 0
		case "start":
			if len(args) < 3 { fmt.Fprintln(os.Stderr, "Usage: lnxforge sdk emulator start <device-name>"); return 2 }
			if err := sdk.StartEmulator(args[2]); err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
			return 0
		default:
			fmt.Fprintln(os.Stderr, "Usage: lnxforge sdk emulator create [profile]|list|start <device-name>")
			return 2
		}
	default:
		fmt.Fprintln(os.Stderr, "Usage: lnxforge sdk doctor|flutter install|android install|emulator create|list|start")
		return 2
	}
}

func splitCSV(value string) []string {
	var result []string
	for _, item := range strings.Split(value, ",") {
		item = strings.TrimSpace(item)
		if item != "" { result = append(result, item) }
	}
	return result
}

func printJSON(value any) {
	encoder := json.NewEncoder(os.Stdout)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(value); err != nil { fmt.Fprintf(os.Stderr, "encoding output: %v\n", err) }
}

func confirm(prompt string) bool {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	answer, err := reader.ReadString('\n')
	if err != nil && answer == "" { return false }
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes"
}

func check(label string, ok bool, detail string) {
	fmt.Printf("[%s] %-28s %s\n", status(ok), label, detail)
}

func status(ok bool) string {
	if ok { return " OK " }
	return "FAIL"
}

func optionalMessage(err error, success, failure string) string {
	if err == nil { return success }
	return failure
}

func valueOrUnknown(value string) string {
	if strings.TrimSpace(value) == "" { return "Unknown" }
	return value
}



func runVM(args []string, manager pkgmgr.Manager) int {
	action := "doctor"
	if len(args) > 0 { action = args[0] }
	switch action {
	case "doctor", "check", "status":
		fmt.Print(toolbox.VirtualizationReport())
		return 0
	case "setup", "install":
		plan, err := toolbox.Plan("virtualization", manager.Kind)
		if err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		fmt.Println("LNXForge · QEMU / KVM virtualization setup")
		fmt.Println("Packages:", strings.Join(plan.Packages, ", "))
		if len(plan.Unsupported) > 0 { fmt.Println("Not mapped:", strings.Join(plan.Unsupported, ", ")) }
		fmt.Println("This installs a local VM hypervisor and enables the libvirt service.")
		fmt.Println("Your account may be added to the libvirt/kvm groups; log out and back in afterward.")
		if !confirm("Continue? [y/N] ") { fmt.Println("Cancelled."); return 0 }
		if err := manager.Install(plan.Packages); err != nil { fmt.Fprintf(os.Stderr, "Package installation failed: %v\n", err); return 1 }
		if err := toolbox.ConfigureVirtualization(); err != nil {
			fmt.Fprintf(os.Stderr, "Packages installed, but virtualization configuration needs attention: %v\n", err)
			fmt.Println("Run 'lnx vm doctor' after fixing the service or group configuration.")
			return 1
		}
		fmt.Println("Virtualization packages installed and libvirt configured.")
		fmt.Println("Log out and back in before opening Virtual Machine Manager.")
		return 0
	default:
		fmt.Fprintln(os.Stderr, "Usage: lnx vm setup|doctor")
		return 2
	}
}

func runSecurity(args []string, manager pkgmgr.Manager) int {
	action := "list"
	if len(args) > 0 { action = args[0] }
	switch action {
	case "list":
		bundle, _ := toolbox.FindBundle("security")
		fmt.Println("LNXForge · Authorized security lab")
		fmt.Println(bundle.Description)
		plan, err := toolbox.Plan("security", manager.Kind)
		if err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		fmt.Println("Packages:", strings.Join(plan.Packages, ", "))
		if len(plan.Unsupported) > 0 { fmt.Println("Not mapped:", strings.Join(plan.Unsupported, ", ")) }
		fmt.Println("Use these tools only on systems and networks you own or have explicit permission to assess.")
		return 0
	case "install", "setup":
		plan, err := toolbox.Plan("security", manager.Kind)
		if err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		fmt.Println("LNXForge · Authorized security lab installation")
		fmt.Println("Packages:", strings.Join(plan.Packages, ", "))
		if len(plan.Unsupported) > 0 { fmt.Println("Not mapped:", strings.Join(plan.Unsupported, ", ")) }
		fmt.Println("This toolkit includes network discovery and packet-analysis utilities.")
		fmt.Println("Use it only on systems and networks you own or are explicitly authorized to test.")
		if !confirm("Install these tools? [y/N] ") { fmt.Println("Cancelled."); return 0 }
		if err := manager.Install(plan.Packages); err != nil { fmt.Fprintf(os.Stderr, "Security tools installation failed: %v\n", err); return 1 }
		fmt.Println("Security lab tools installed.")
		return 0
	case "doctor", "check":
		fmt.Println("LNXForge · Security tool availability")
		for _, name := range []string{"nmap", "tshark", "wireshark", "tcpdump", "traceroute", "whois", "dig", "nc"} {
			path, err := exec.LookPath(name)
			if err == nil { fmt.Printf("[ OK ] %-14s %s\n", name, path) } else { fmt.Printf("[MISS] %s\n", name) }
		}
		return 0
	default:
		fmt.Fprintln(os.Stderr, "Usage: lnx security list|install|doctor")
		return 2
	}
}

func runHardware(args []string, manager pkgmgr.Manager) int {
	action := "check"
	if len(args) > 0 { action = args[0] }
	switch action {
	case "check", "doctor", "status":
		fmt.Print(toolbox.HardwareReport())
		return 0
	case "install-tools", "install":
		plan, err := toolbox.Plan("hardware", manager.Kind)
		if err != nil { fmt.Fprintf(os.Stderr, "%v\n", err); return 1 }
		fmt.Println("LNXForge · Hardware utility installation")
		fmt.Println("Packages:", strings.Join(plan.Packages, ", "))
		if len(plan.Unsupported) > 0 { fmt.Println("Not mapped:", strings.Join(plan.Unsupported, ", ")) }
		fmt.Println("These are diagnostic utilities; they do not modify firmware or storage.")
		if !confirm("Install hardware utilities? [y/N] ") { fmt.Println("Cancelled."); return 0 }
		if err := manager.Install(plan.Packages); err != nil { fmt.Fprintf(os.Stderr, "Hardware tools installation failed: %v\n", err); return 1 }
		fmt.Println("Hardware utilities installed. Run 'lnx hardware check' again.")
		return 0
	default:
		fmt.Fprintln(os.Stderr, "Usage: lnx hardware check|install-tools")
		return 2
	}
}

func runDesktop(args []string, info system.Info, manager pkgmgr.Manager) int {
	action := "status"
	if len(args) > 0 { action = args[0] }
	switch action {
	case "status", "check":
		fmt.Printf("LNXForge · Desktop customization\nDesktop: %s\n", info.Desktop)
		fmt.Println("GTK theme packs:")
		for _, theme := range themes.Catalog() { fmt.Printf("  %-12s %s — %s\n", theme.ID, theme.Name, theme.Style) }
		if strings.Contains(strings.ToLower(info.Desktop), "gnome") {
			fmt.Println("GNOME Tweaks and Extension Manager: supported")
		} else {
			fmt.Println("GNOME Tweaks: not applicable to this detected desktop.")
		}
		fmt.Println("Manage GTK packs with: lnx desktop themes list|install|apply")
		return 0
	case "install-tools", "tools":
		fmt.Printf("Desktop detected: %s\n", info.Desktop)
		if !confirm("Install GNOME Tweaks and the Extension Manager? [y/N] ") { fmt.Println("Cancelled."); return 0 }
		if err := toolbox.InstallDesktopTools(info, manager); err != nil { fmt.Fprintf(os.Stderr, "Desktop utilities installation failed: %v\n", err); return 1 }
		fmt.Println("GNOME desktop utilities installed.")
		return 0
	case "themes":
		return runThemes(args[1:], info, manager)
	default:
		fmt.Fprintln(os.Stderr, "Usage: lnx desktop status|install-tools|themes list|install|apply")
		return 2
	}
}

func runDevtools(args []string, manager pkgmgr.Manager) int {
	action := "list"
	if len(args) > 0 { action = args[0] }
	switch action {
	case "list":
		fmt.Println("LNXForge · Developer utilities")
		fmt.Println("  pnpm       Official JavaScript package manager installer")
		fmt.Println("  bun        Official Bun runtime installer")
		fmt.Println("  opencode   Official OpenCode terminal coding agent")
		fmt.Println("  opencode-desktop Official OpenCode Desktop AppImage (SHA-256 verified)")
		fmt.Println("  hex        Official Hex local voice-dictation app")
		fmt.Println("  helix      Native Helix terminal editor package")
		fmt.Println("  github-cli GitHub CLI (gh)")
		fmt.Println("  terminal   Zsh, plugins, fzf, ripgrep, fd, bat and jq")
		fmt.Println("  developer  GitHub CLI and Rust Analyzer")
		fmt.Println("\nInstall one: lnx devtools install NAME")
		fmt.Println("Install all: lnx devtools install-all")
		return 0
	case "install":
		if len(args) < 2 { fmt.Fprintln(os.Stderr, "Usage: lnx devtools install <pnpm|bun|opencode|opencode-desktop|hex|helix|github-cli|terminal|developer>"); return 2 }
		fmt.Printf("Installing developer tool: %s\n", args[1])
		if !confirm("Continue? [y/N] ") { fmt.Println("Cancelled."); return 0 }
		if err := toolbox.InstallDeveloperTool(args[1], manager); err != nil { fmt.Fprintf(os.Stderr, "Developer tool installation failed: %v\n", err); return 1 }
		fmt.Printf("%s installed or configured.\n", args[1])
		return 0
	case "install-all", "all":
		fmt.Println("This installs terminal utilities, GitHub CLI, Rust Analyzer, Helix, pnpm, Bun, OpenCode CLI + Desktop, and Hex.")
		fmt.Println("The runtime installers are downloaded only from their official HTTPS endpoints.")
		if !confirm("Install the complete developer utility set? [y/N] ") { fmt.Println("Cancelled."); return 0 }
		if err := toolbox.InstallAllDeveloperTools(manager); err != nil { fmt.Fprintf(os.Stderr, "Developer setup stopped: %v\n", err); return 1 }
		fmt.Println("Developer utility setup completed.")
		return 0
	default:
		fmt.Fprintln(os.Stderr, "Usage: lnx devtools list|install <NAME>|install-all")
		return 2
	}
}
