package tui

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/icrmahin/LNXForge/internal/pkgmgr"
	"github.com/icrmahin/LNXForge/internal/system"
)

type key int

const (
	keyOther key = iota
	keyUp
	keyDown
	keyEnter
	keySpace
	keyQuit
	keyInstall
	keyYes
	keyNo
	keyCtrlC
)

type terminal struct {
	state  string
	reader *bufio.Reader
	active bool
}

func Run(version string, info system.Info, manager pkgmgr.Manager, initialScreen string) error {
	t, err := newTerminal()
	if err != nil {
		return fmt.Errorf("interactive mode needs a real terminal and the stty utility: %w", err)
	}
	defer t.Close()

	screen := "home"
	if initialScreen == "setup" {
		screen = "setup"
	}
	cursor := 0
	profiles := pkgmgr.Profiles()
	selected := make([]bool, len(profiles))
	for index, profile := range profiles {
		selected[index] = profile.Default
	}

	for {
		t.render(screen, version, info, manager, cursor, profiles, selected)
		pressed, readErr := t.ReadKey()
		if readErr != nil {
			return readErr
		}
		if pressed == keyCtrlC {
			return nil
		}

		switch screen {
		case "home":
			const items = 6
			switch pressed {
			case keyUp:
				cursor = (cursor - 1 + items) % items
			case keyDown:
				cursor = (cursor + 1) % items
			case keyQuit:
				return nil
			case keyEnter:
				switch cursor {
				case 0: screen, cursor = "setup", 0
				case 1: screen = "system"
				case 2: screen = "doctor"
				case 3: screen = "update"
				case 4: screen = "about"
				case 5: return nil
				}
			}

		case "setup":
			switch pressed {
			case keyUp:
				cursor = (cursor - 1 + len(profiles)) % len(profiles)
			case keyDown:
				cursor = (cursor + 1) % len(profiles)
			case keySpace, keyEnter:
				selected[cursor] = !selected[cursor]
			case keyInstall:
				screen = "preview"
			case keyQuit:
				screen, cursor = "home", 0
			}

		case "preview":
			switch pressed {
			case keyYes:
				plan := pkgmgr.BuildPlan(selectedProfileIDs(profiles, selected), manager.Kind)
				if len(plan.Packages) == 0 {
					t.Close()
					fmt.Println("No installable packages were found for this selection and package manager.")
					fmt.Println("Unsupported selections:", strings.Join(plan.Unsupported, ", "))
					return nil
				}
				t.Close()
				fmt.Println("LNXForge · Installing selected tools")
				fmt.Println("Packages:", strings.Join(plan.Packages, ", "))
				if err := manager.Install(plan.Packages); err != nil {
					fmt.Fprintf(os.Stderr, "\nInstallation failed: %v\n", err)
					return err
				}
				fmt.Println("\nInstallation completed.")
				return nil
			case keyNo, keyQuit:
				screen = "setup"
			}

		case "update":
			switch pressed {
			case keyYes:
				if !manager.Available() {
					screen = "home"
					continue
				}
				t.Close()
				fmt.Println("LNXForge · Updating system packages")
				if err := manager.Update(); err != nil {
					fmt.Fprintf(os.Stderr, "\nUpdate failed: %v\n", err)
					return err
				}
				fmt.Println("\nSystem update completed.")
				return nil
			case keyNo, keyQuit:
				screen, cursor = "home", 0
			}

		case "system", "doctor", "about":
			if pressed == keyQuit || pressed == keyEnter {
				screen, cursor = "home", 0
			}
		}
	}
}

func newTerminal() (*terminal, error) {
	info, err := os.Stdin.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 {
		return nil, fmt.Errorf("stdin is not an interactive terminal")
	}
	stty, err := exec.LookPath("stty")
	if err != nil {
		return nil, fmt.Errorf("stty was not found")
	}
	stateCommand := exec.Command(stty, "-g")
	stateCommand.Stdin = os.Stdin
	stateBytes, err := stateCommand.Output()
	if err != nil {
		return nil, fmt.Errorf("could not read terminal settings: %w", err)
	}
	state := strings.TrimSpace(string(stateBytes))
	rawCommand := exec.Command(stty, "raw", "-echo")
	rawCommand.Stdin = os.Stdin
	if err := rawCommand.Run(); err != nil {
		return nil, fmt.Errorf("could not enable interactive terminal mode: %w", err)
	}
	t := &terminal{state: state, reader: bufio.NewReader(os.Stdin), active: true}
	fmt.Print("\x1b[?1049h\x1b[?25l")
	return t, nil
}

func (t *terminal) Close() {
	if t == nil || !t.active {
		return
	}
	fmt.Print("\x1b[?25h\x1b[?1049l")
	restoreCommand := exec.Command("stty", t.state)
	restoreCommand.Stdin = os.Stdin
	_ = restoreCommand.Run()
	t.active = false
}

func (t *terminal) ReadKey() (key, error) {
	value, err := t.reader.ReadByte()
	if err != nil {
		return keyOther, err
	}
	switch value {
	case 3: return keyCtrlC, nil
	case 13, 10: return keyEnter, nil
	case ' ': return keySpace, nil
	case 'q', 'Q': return keyQuit, nil
	case 's', 'S': return keyInstall, nil
	case 'y', 'Y': return keyYes, nil
	case 'n', 'N': return keyNo, nil
	case 0x1b:
		second, err := t.reader.ReadByte()
		if err != nil || second != '[' { return keyOther, nil }
		third, err := t.reader.ReadByte()
		if err != nil { return keyOther, nil }
		switch third {
		case 'A': return keyUp, nil
		case 'B': return keyDown, nil
		}
	}
	return keyOther, nil
}

func selectedProfileIDs(profiles []pkgmgr.Profile, selected []bool) []string {
	var ids []string
	for index, profile := range profiles {
		if index < len(selected) && selected[index] {
			ids = append(ids, profile.ID)
		}
	}
	return ids
}

func (t *terminal) render(screen, version string, info system.Info, manager pkgmgr.Manager, cursor int, profiles []pkgmgr.Profile, selected []bool) {
	fmt.Print("\x1b[2J\x1b[H")
	cyan := "\x1b[38;2;95;210;222m"
	muted := "\x1b[38;2;139;151;160m"
	white := "\x1b[38;2;235;240;242m"
	green := "\x1b[38;2;123;211;159m"
	reset := "\x1b[0m"

	fmt.Printf("%s╭──────────────────────────────────────────────────────────────────────╮%s\n", muted, reset)
	fmt.Printf("%s│%s  %sLNXFORGE%s  %s· Linux workstation control center%s                 %s│%s\n", muted, reset, cyan, reset, muted, reset, muted, reset)
	fmt.Printf("%s│%s  %sYour Linux. Your stack. Your control.%s                    %s%8s%s %s│%s\n", muted, reset, white, reset, muted, version, muted, muted, reset)
	fmt.Printf("%s╰──────────────────────────────────────────────────────────────────────╯%s\n", muted, reset)
	fmt.Printf("  %s%s%s  ·  %s%s%s  ·  %s%s%s\n\n", cyan, info.PrettyName, reset, muted, info.Desktop, reset, muted, manager.Kind, reset)

	switch screen {
	case "home":
		fmt.Printf("  %sCONTROL CENTER%s\n\n", cyan, reset)
		items := []string{"Guided developer setup", "System overview", "Run diagnostics", "Update system packages", "About LNXForge", "Exit"}
		for index, item := range items {
			if index == cursor { fmt.Printf("  %s❯  %-64s%s\n", cyan, item, reset) } else { fmt.Printf("     %s\n", item) }
		}
		fmt.Printf("\n  %s↑/↓ Navigate   Enter Select   q Quit%s\n", muted, reset)

	case "setup":
		fmt.Printf("  %sGUIDED DEVELOPER SETUP%s\n", cyan, reset)
		fmt.Printf("  %sChoose one or more stacks. Essentials are selected by default.%s\n\n", muted, reset)
		for index, profile := range profiles {
			marker := "[ ]"
			if selected[index] { marker = "[✓]" }
			pointer := "  "
			if index == cursor { pointer = cyan + "❯ " + reset }
			color := white
			if selected[index] { color = green }
			fmt.Printf("  %s%s %s%s\n", pointer, marker, color, profile.Name+reset)
		}
		fmt.Printf("\n  %s%s%s\n", white, profiles[cursor].Description, reset)
		if profiles[cursor].Note != "" { fmt.Printf("  %sNote: %s%s\n", muted, profiles[cursor].Note, reset) }
		fmt.Printf("  %s%d profiles selected%s\n", muted, countSelected(selected), reset)
		fmt.Printf("\n  %sSpace/Enter Toggle   s Review installation   q Back%s\n", muted, reset)

	case "preview":
		plan := pkgmgr.BuildPlan(selectedProfileIDs(profiles, selected), manager.Kind)
		fmt.Printf("  %sINSTALLATION REVIEW%s\n\n", cyan, reset)
		fmt.Printf("  Package manager: %s\n", manager.Kind)
		fmt.Printf("  Selected profiles: %s\n\n", strings.Join(profileNames(profiles, selected), ", "))
		for index, profile := range profiles {
			if index < len(selected) && selected[index] && profile.Note != "" {
				fmt.Printf("  %sNote (%s): %s%s\n", muted, profile.Name, profile.Note, reset)
			}
		}
		fmt.Printf("  %sPackages to install%s\n", white, reset)
		if len(plan.Packages) == 0 { fmt.Printf("  %sNo compatible packages found.%s\n", muted, reset) }
		for _, name := range plan.Packages { fmt.Printf("    · %s\n", name) }
		if len(plan.Unsupported) > 0 {
			fmt.Printf("\n  %sNot available in this adapter: %s%s\n", muted, strings.Join(plan.Unsupported, ", "), reset)
		}
		fmt.Printf("\n  %sCommand preview%s\n  %s\n", white, reset, manager.InstallPreview(plan.Packages))
		fmt.Printf("\n  %sThis will modify system packages and may request administrator access.%s\n", muted, reset)
		fmt.Printf("\n  %sPress y to install   n to go back%s\n", cyan, reset)

	case "system":
		fmt.Printf("  %sSYSTEM OVERVIEW%s\n\n", cyan, reset)
		rows := [][2]string{{"Distribution", info.PrettyName}, {"Distribution ID", info.ID}, {"Version", info.VersionID}, {"Architecture", info.Architecture}, {"Kernel", info.Kernel}, {"Desktop environment", info.Desktop}, {"Desktop session", info.SessionType}, {"Shell", info.Shell}, {"Package manager", manager.Kind}}
		for _, row := range rows { fmt.Printf("  %-22s %s\n", row[0], value(row[1])) }
		fmt.Printf("\n  %sPress Enter or q to return%s\n", muted, reset)

	case "doctor":
		fmt.Printf("  %sENVIRONMENT DIAGNOSTICS%s\n\n", cyan, reset)
		showCheck("Linux distribution", info.ID != "", value(info.PrettyName))
		showCheck("Package manager", manager.Available(), value(manager.Kind))
		_, sttyErr := exec.LookPath("stty")
		showCheck("Terminal controls", sttyErr == nil, "stty")
		_, sudoErr := exec.LookPath("sudo")
		_, doasErr := exec.LookPath("doas")
		showCheck("Privilege escalation", os.Geteuid() == 0 || sudoErr == nil || doasErr == nil, "sudo or doas")
		fmt.Printf("  %s %-24s %s (optional)\n", "[INFO]", "Desktop environment", info.Desktop)
		showCheck("Shell detection", info.Shell != "Unknown", info.Shell)
		if !manager.Available() { fmt.Printf("\n  %sNo package-manager adapter is available for this distribution yet.%s\n", muted, reset) }
		fmt.Printf("\n  %sPress Enter or q to return%s\n", muted, reset)

	case "update":
		fmt.Printf("  %sSYSTEM UPDATE%s\n\n", cyan, reset)
		if !manager.Available() {
			fmt.Printf("  %sNo supported package manager was detected.%s\n", muted, reset)
		} else {
			fmt.Printf("  The native package manager will update installed system packages.\n\n")
			fmt.Printf("  %sCommand preview%s\n  %s\n", white, reset, manager.UpdatePreview())
			fmt.Printf("\n  %sReview the command before continuing. This may upgrade many packages.%s\n", muted, reset)
		}
		fmt.Printf("\n  %sPress y to continue   n to cancel%s\n", cyan, reset)

	case "about":
		fmt.Printf("  %sABOUT LNXFORGE%s\n\n", cyan, reset)
		fmt.Printf("  A user-controlled Linux workstation and developer environment manager.\n\n")
		fmt.Printf("  First release capabilities\n")
		fmt.Printf("    · Distribution, desktop and shell detection\n")
		fmt.Printf("    · Guided development package installation\n")
		fmt.Printf("    · Native APT, DNF, Pacman and Zypper adapters\n")
		fmt.Printf("    · System diagnostics and package updates\n\n")
		fmt.Printf("  Themes, application catalogs, profiles and debloating are planned modules.\n")
		fmt.Printf("\n  %shttps://github.com/icrmahin/LNXForge%s\n", cyan, reset)
		fmt.Printf("\n  %sPress Enter or q to return%s\n", muted, reset)
	}
}

func countSelected(selected []bool) int {
	count := 0
	for _, value := range selected { if value { count++ } }
	return count
}

func profileNames(profiles []pkgmgr.Profile, selected []bool) []string {
	var names []string
	for index, profile := range profiles {
		if index < len(selected) && selected[index] { names = append(names, profile.Name) }
	}
	if len(names) == 0 { return []string{"None"} }
	return names
}

func showCheck(label string, ok bool, detail string) {
	marker := "\x1b[31m✗\x1b[0m"
	if ok { marker = "\x1b[32m✓\x1b[0m" }
	fmt.Printf("  %s %-24s %s\n", marker, label, detail)
}

func value(value string) string {
	if strings.TrimSpace(value) == "" { return "Unknown" }
	return value
}
