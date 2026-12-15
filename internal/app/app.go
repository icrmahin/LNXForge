package app

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/icrmahin/LNXForge/internal/pkgmgr"
	"github.com/icrmahin/LNXForge/internal/system"
	"github.com/icrmahin/LNXForge/internal/tui"
)

func Run(version string, args []string) int {
	info := system.Detect()
	manager := pkgmgr.New(info.PackageManager, info.PackageManagerPath)
	if len(args) == 0 {
		if err := tui.Run(version, info, manager, "home"); err != nil {
			fmt.Fprintf(os.Stderr, "LNXForge: %v\n\n", err)
			printHelp()
			return 1
		}
		return 0
	}
	switch args[0] {
	case "help", "--help", "-h": printHelp(); return 0
	case "version", "--version", "-v": fmt.Printf("LNXForge %s\n", version); return 0
	case "system", "info": printSystem(info); return 0
	case "doctor", "check": printDoctor(info, manager); return 0
	case "setup":
		if err := tui.Run(version, info, manager, "setup"); err != nil {
			fmt.Fprintf(os.Stderr, "LNXForge: %v\n", err)
			return 1
		}
		return 0
	case "update", "upgrade": return runUpdate(manager)
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", args[0])
		printHelp()
		return 2
	}
}

func printHelp() {
	fmt.Println(`LNXForge — Linux workstation and developer environment manager

Usage:
  lnxforge              Open the interactive control center
  lnxforge setup        Open guided developer setup
  lnxforge system       Show detected system information
  lnxforge doctor       Run environment diagnostics
  lnxforge update       Update system packages (asks for confirmation)
  lnxforge version      Print version
  lnxforge help         Show this help

The first release supports package installation through APT, DNF, Pacman and Zypper.
Desktop environments and shells are detected independently; no desktop is required.`)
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

func confirm(prompt string) bool {
	fmt.Print(prompt)
	reader := bufio.NewReader(os.Stdin)
	answer, err := reader.ReadString('\n')
	if err != nil && answer == "" { return false }
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes"
}

func check(label string, ok bool, detail string) {
	status := "FAIL"
	if ok { status = " OK " }
	fmt.Printf("[%s] %-28s %s\n", status, label, detail)
}

func valueOrUnknown(value string) string {
	if strings.TrimSpace(value) == "" { return "Unknown" }
	return value
}
