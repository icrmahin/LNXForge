package tui

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"strconv"

	"github.com/icrmahin/LNXForge/internal/apps"
	"github.com/icrmahin/LNXForge/internal/debloat"
	"github.com/icrmahin/LNXForge/internal/pkgmgr"
	"github.com/icrmahin/LNXForge/internal/profile"
	"github.com/icrmahin/LNXForge/internal/sdk"
	"github.com/icrmahin/LNXForge/internal/system"
	"github.com/icrmahin/LNXForge/internal/themes"
	"github.com/icrmahin/LNXForge/internal/toolbox"
	"github.com/icrmahin/LNXForge/internal/tasks"
	"github.com/icrmahin/LNXForge/internal/workstation"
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
	keySave
	keyDelete
	keyApply
	keyCtrlC
	keySelectAll
	keySearch
	keyCategoryPrev
	keyCategoryNext
)

type terminal struct {
	state  string
	reader *bufio.Reader
	active bool
	sizeBypass bool
}

type Options struct {
	SizeBypass bool
}

func Run(version string, info system.Info, manager pkgmgr.Manager, initialScreen string) error {
	return RunWithOptions(version, info, manager, initialScreen, Options{})
}

func RunWithOptions(version string, info system.Info, manager pkgmgr.Manager, initialScreen string, options Options) error {
	t, err := newTerminalWithOptions(options)
	if err != nil {
		return fmt.Errorf("interactive mode needs a real terminal and the stty utility: %w", err)
	}
	defer t.Close()

	screen := "home"
	if initialScreen == "setup" { screen = "setup" }
	cursor := 0
	message := ""
	profiles := pkgmgr.Profiles()
	stackSelected := make([]bool, len(profiles))
	for index, item := range profiles { stackSelected[index] = item.Default }
	appCatalog := apps.Catalog()
	appSelected := make([]bool, len(appCatalog))
	themeCatalog := themes.Catalog()
	themeSelected := ""
	themeReturnScreen := "home"
	var cleanupCandidates []debloat.Candidate
	cleanupSelected := []bool{}
	savedProfiles := []profile.Manifest{}
	selectedProfile := -1
	toolboxAction := ""
	taskCatalog := tasks.Catalog(manager.Kind, info)
	taskSelected := make(map[string]bool)
	taskCategory := "All"
	taskQuery := ""
	var taskPlan tasks.Plan

	for {
		t.render(screen, version, info, manager, cursor, profiles, stackSelected, appCatalog, appSelected, themeCatalog, themeSelected, cleanupCandidates, cleanupSelected, savedProfiles, selectedProfile, toolboxAction, taskCatalog, taskSelected, taskCategory, taskQuery, taskPlan, message)
		pressed, readErr := t.ReadKey()
		if readErr != nil { return readErr }
		if pressed == keyCtrlC { return nil }

		switch screen {
		case "home":
			const items = 13
			switch pressed {
			case keyUp: cursor = (cursor - 1 + items) % items
			case keyDown: cursor = (cursor + 1) % items
			case keyQuit: return nil
			case keyEnter:
				message = ""
				switch cursor {
				case 0: screen, cursor = "setup", 0
				case 1: screen, cursor = "apps", 0
				case 2: screen, cursor = "tasks", 0
				case 3: screen, cursor = "desktop", 0
				case 4:
					cleanupCandidates, err = debloat.Scan(manager)
					if err != nil { message = err.Error(); cleanupCandidates = nil }
					cleanupSelected = make([]bool, len(cleanupCandidates))
					screen, cursor = "debloat", 0
				case 5: screen, cursor = "toolbox", 0
				case 6:
					savedProfiles, _ = profile.List()
					screen, cursor, selectedProfile = "profiles", 0, -1
				case 7: screen, cursor = "sdk", 0
				case 8: screen = "system"
				case 9: screen = "doctor"
				case 10: screen = "update"
				case 11: screen = "about"
				case 12: return nil
				}
			}

		case "setup":
			switch pressed {
			case keyUp: cursor = (cursor - 1 + len(profiles)) % len(profiles)
			case keyDown: cursor = (cursor + 1) % len(profiles)
			case keySpace, keyEnter: stackSelected[cursor] = !stackSelected[cursor]
			case keyInstall: screen, cursor = "preview", 0
			case keySave:
				name, lineErr := t.ReadLine("Save current workstation selections as profile name: ")
				if lineErr != nil { message = lineErr.Error(); continue }
				if strings.TrimSpace(name) == "" { message = "Profile save cancelled."; continue }
				manifest := buildCurrentManifest(name, profiles, stackSelected, appCatalog, appSelected, themeSelected, info)
				err = profile.Save(manifest)
				if err != nil { message = err.Error() } else { message = "Saved profile: " + strings.TrimSpace(name) }
			case keyQuit: screen, cursor = "home", 0
			}

		case "preview":
			switch pressed {
			case keyYes:
				plan := pkgmgr.BuildPlan(selectedProfileIDs(profiles, stackSelected), manager.Kind)
				if len(plan.Packages) == 0 { message = "No supported packages were found for this selection."; screen = "setup"; continue }
				t.Close()
				fmt.Println("LNXForge · Installing selected tools")
				fmt.Println("Packages:", strings.Join(plan.Packages, ", "))
				err = manager.Install(plan.Packages)
				if err != nil { fmt.Fprintf(os.Stderr, "\nInstallation failed: %v\n", err) } else { fmt.Println("\nInstallation completed.") }
				waitForEnter()
				return err
			case keyNo, keyQuit: screen, cursor = "setup", 0
			}

		case "apps":
			switch pressed {
			case keyUp: cursor = (cursor - 1 + len(appCatalog)) % len(appCatalog)
			case keyDown: cursor = (cursor + 1) % len(appCatalog)
			case keySpace, keyEnter: appSelected[cursor] = !appSelected[cursor]
			case keySelectAll: for index := range appSelected { appSelected[index] = true }
			case keyInstall:
				if countSelected(appSelected) == 0 { message = "Select at least one application."; continue }
				screen = "apps-preview"
			case keyQuit: screen, cursor = "home", 0
			}

		case "apps-preview":
			switch pressed {
			case keyYes:
				t.Close()
				fmt.Println("LNXForge · Installing selected Flathub applications")
				err = apps.Install(selectedAppIDs(appCatalog, appSelected), manager)
				if err != nil { fmt.Fprintf(os.Stderr, "\nApplication installation failed: %v\n", err) } else { fmt.Println("\nApplications installed.") }
				waitForEnter()
				return err
			case keyNo, keyQuit: screen = "apps"
			}

		case "themes":
			switch pressed {
			case keyUp: cursor = (cursor - 1 + len(themeCatalog)) % len(themeCatalog)
			case keyDown: cursor = (cursor + 1) % len(themeCatalog)
			case keyEnter, keyInstall:
				themeSelected = themeCatalog[cursor].ID
				screen = "themes-preview"
			case keyQuit: screen, cursor = themeReturnScreen, 0
			}

		case "themes-preview":
			switch pressed {
			case keyYes:
				t.Close()
				fmt.Printf("LNXForge · Installing %s theme\n", themeSelected)
				fmt.Println("Upstream GTK theme installers may download source and compile user-level theme assets.")
				err = themes.Install(themeSelected, info, manager)
				if err != nil { fmt.Fprintf(os.Stderr, "\nTheme installation failed: %v\n", err) } else { fmt.Println("\nTheme installed and applied where supported.") }
				waitForEnter()
				return err
			case keyNo, keyQuit: screen = "themes"
			}

		case "debloat":
			switch pressed {
			case keyUp:
				if len(cleanupCandidates) > 0 { cursor = (cursor - 1 + len(cleanupCandidates)) % len(cleanupCandidates) }
			case keyDown:
				if len(cleanupCandidates) > 0 { cursor = (cursor + 1) % len(cleanupCandidates) }
			case keySpace, keyEnter:
				if cursor < len(cleanupSelected) { cleanupSelected[cursor] = !cleanupSelected[cursor] }
			case keyInstall:
				if countSelected(cleanupSelected) == 0 { message = "Select at least one cleanup candidate."; continue }
				screen = "debloat-preview"
			case keyQuit: screen, cursor, message = "home", 0, ""
			}

		case "debloat-preview":
			switch pressed {
			case keyYes:
				selected := selectedCandidates(cleanupCandidates, cleanupSelected)
				var systemPackages, flatpakIDs []string
				for _, item := range selected {
					if item.Source == "system" { systemPackages = append(systemPackages, item.Name) }
					if item.Source == "flatpak" { flatpakIDs = append(flatpakIDs, item.Name) }
				}
				var preview string
				if len(systemPackages) > 0 {
					preview, err = manager.PreviewRemove(systemPackages)
					if err != nil { message = "Removal simulation failed: " + err.Error(); screen = "debloat"; continue }
				}
				t.Close()
				fmt.Println("LNXForge · Native package removal simulation")
				if preview != "" { fmt.Println(preview) }
				if len(flatpakIDs) > 0 {
					fmt.Println("\nFlatpak applications selected (app data is retained):")
					for _, id := range flatpakIDs { fmt.Printf("  · %s\n", id) }
				}
				if !confirmInShell("\nProceed with this exact selection? [y/N] ") {
					fmt.Println("Cleanup cancelled.")
					waitForEnter()
					return nil
				}
				err = debloat.Remove(manager, selected)
				if err != nil { fmt.Fprintf(os.Stderr, "\nCleanup failed: %v\n", err) } else { fmt.Println("\nSelected cleanup completed.") }
				waitForEnter()
				return err
			case keyNo, keyQuit: screen = "debloat"
			}

		case "profiles":
			switch pressed {
			case keyUp:
				if len(savedProfiles) > 0 { cursor = (cursor - 1 + len(savedProfiles)) % len(savedProfiles) }
			case keyDown:
				if len(savedProfiles) > 0 { cursor = (cursor + 1) % len(savedProfiles) }
			case keyEnter:
				if cursor < len(savedProfiles) { selectedProfile = cursor; screen = "profile-detail" }
			case keySave:
				name, lineErr := t.ReadLine("Save current workstation selections as profile name: ")
				if lineErr != nil { message = lineErr.Error(); continue }
				if strings.TrimSpace(name) == "" { message = "Profile save cancelled."; continue }
				manifest := buildCurrentManifest(name, profiles, stackSelected, appCatalog, appSelected, themeSelected, info)
				err = profile.Save(manifest)
				if err != nil { message = err.Error() } else {
					savedProfiles, _ = profile.List()
					message = "Saved profile: " + strings.TrimSpace(name)
				}
			case keyDelete:
				if cursor < len(savedProfiles) {
					if err := profile.Delete(savedProfiles[cursor].Name); err != nil { message = err.Error() } else {
						savedProfiles, _ = profile.List()
						if cursor >= len(savedProfiles) { cursor = max(0, len(savedProfiles)-1) }
						message = "Profile deleted."
					}
				}
			case keyQuit: screen, cursor, message = "home", 0, ""
			}

		case "profile-detail":
			switch pressed {
			case keyQuit, keyEnter: screen = "profiles"
			case keyApply:
				if selectedProfile >= 0 && selectedProfile < len(savedProfiles) {
					_, err = workstation.PrepareProfile(savedProfiles[selectedProfile], manager, info)
					if err != nil { message = err.Error() } else { message = ""; screen = "profile-apply-preview" }
				}
			case keyDelete:
				if selectedProfile >= 0 && selectedProfile < len(savedProfiles) {
					err = profile.Delete(savedProfiles[selectedProfile].Name)
					savedProfiles, _ = profile.List()
					selectedProfile = -1
					screen, cursor = "profiles", 0
					if err != nil { message = err.Error() } else { message = "Profile deleted." }
				}
			}

		case "profile-apply-preview":
			switch pressed {
			case keyYes:
				if selectedProfile < 0 || selectedProfile >= len(savedProfiles) { screen = "profiles"; continue }
				manifest := savedProfiles[selectedProfile]
				if _, err = workstation.PrepareProfile(manifest, manager, info); err != nil { message = err.Error(); screen = "profile-detail"; continue }
				t.Close()
				fmt.Printf("LNXForge · Applying workstation profile: %s\n", manifest.Name)
				fmt.Println("This applies system packages, Flatpak apps, theme assets and SDKs in sequence.")
				fmt.Println("The operation is not transactional; completed installations are not automatically rolled back.")
				err = workstation.ApplyProfile(manifest, manager, info)
				if err != nil { fmt.Fprintf(os.Stderr, "\nProfile application stopped: %v\n", err) } else { fmt.Println("\nProfile application completed.") }
				waitForEnter()
				return err
			case keyNo, keyQuit: screen = "profile-detail"
			}

		case "sdk":
			switch pressed {
			case keyUp: cursor = (cursor - 1 + 6) % 6
			case keyDown: cursor = (cursor + 1) % 6
			case keyEnter:
				switch cursor {
				case 0: screen = "sdk-flutter-preview"
				case 1: screen = "sdk-android-preview"
				case 2: screen = "sdk-android-update-preview"
				case 3: screen = "sdk-emulator-create-preview"
				case 4:
					t.Close()
					fmt.Println("LNXForge · Android emulators")
					err = sdk.ListEmulators()
					if err != nil { fmt.Fprintf(os.Stderr, "%v\n", err) }
					waitForEnter()
					return err
				case 5:
					name, lineErr := t.ReadLine("Android emulator name to start: ")
					if lineErr != nil { message = lineErr.Error(); continue }
					if strings.TrimSpace(name) == "" { message = "Start cancelled."; continue }
					t.Close()
					err = sdk.StartEmulator(strings.TrimSpace(name))
					if err != nil { fmt.Fprintf(os.Stderr, "%v\n", err) }
					waitForEnter()
					return err
				}
			case keyQuit: screen, cursor = "home", 0
			}

		case "sdk-flutter-preview", "sdk-android-preview", "sdk-android-update-preview", "sdk-emulator-create-preview":
			switch pressed {
			case keyYes:
				t.Close()
				switch screen {
				case "sdk-flutter-preview":
					fmt.Println("LNXForge · Installing Flutter stable")
					err = sdk.InstallFlutter()
				case "sdk-android-preview":
					fmt.Println("LNXForge · Installing Google Android CLI and SDK")
					err = sdk.InstallAndroid()
				case "sdk-android-update-preview":
					fmt.Println("LNXForge · Updating Android SDK")
					err = sdk.UpdateAndroid()
				case "sdk-emulator-create-preview":
					fmt.Println("LNXForge · Creating medium_phone emulator")
					err = sdk.CreateEmulator("medium_phone")
				}
				if err != nil { fmt.Fprintf(os.Stderr, "\nSDK operation failed: %v\n", err) } else { fmt.Println("\nSDK operation completed.") }
				waitForEnter()
				return err
			case keyNo, keyQuit: screen, cursor = "sdk", 0
			}



		case "tasks":
			visibleTasks := filterTasks(taskCatalog, taskCategory, taskQuery)
			switch pressed {
			case keyUp:
				if len(visibleTasks) > 0 { cursor = (cursor - 1 + len(visibleTasks)) % len(visibleTasks) }
			case keyDown:
				if len(visibleTasks) > 0 { cursor = (cursor + 1) % len(visibleTasks) }
			case keySpace, keyEnter:
				if cursor < len(visibleTasks) {
					item := visibleTasks[cursor]
					if taskSelected[item.ID] {
						delete(taskSelected, item.ID)
					} else if !item.MultiSelect {
						for id := range taskSelected { delete(taskSelected, id) }
						taskSelected[item.ID] = true
					} else {
						for id := range taskSelected {
							selected, ok := tasks.Find(taskCatalog, id)
							if ok && !selected.MultiSelect { delete(taskSelected, id) }
						}
						taskSelected[item.ID] = true
					}
				}
			case keySelectAll:
				multiCount := 0
				allSelected := true
				for _, item := range visibleTasks {
					if !item.MultiSelect { continue }
					multiCount++
					if !taskSelected[item.ID] { allSelected = false }
				}
				if multiCount > 0 && allSelected {
					for _, item := range visibleTasks {
						if item.MultiSelect { delete(taskSelected, item.ID) }
					}
				} else {
					// Selecting a batch clears any previously selected single-action task,
					// even if that item is currently hidden by the category/search filter.
					for id := range taskSelected {
						selected, ok := tasks.Find(taskCatalog, id)
						if ok && !selected.MultiSelect { delete(taskSelected, id) }
					}
					for _, item := range visibleTasks {
						if item.MultiSelect { taskSelected[item.ID] = true }
					}
				}
			case keySearch:
				query, lineErr := t.ReadLine("Search task name/description (empty clears): ")
				if lineErr != nil { message = lineErr.Error() } else { taskQuery = strings.TrimSpace(query) }
				cursor = 0
			case keyCategoryPrev, keyCategoryNext:
				categories := []string{"All", "Applications Setup", "Gaming", "Security", "System Setup", "Utilities"}
				current := 0
				for index, category := range categories { if category == taskCategory { current = index; break } }
				if pressed == keyCategoryPrev { current = (current - 1 + len(categories)) % len(categories) } else { current = (current + 1) % len(categories) }
				taskCategory = categories[current]
				cursor = 0
			case keyInstall:
				var selectedIDs []string
				for id, selected := range taskSelected { if selected { selectedIDs = append(selectedIDs, id) } }
				taskPlan, err = tasks.BuildPlan(taskCatalog, selectedIDs, manager.Kind)
				if err != nil { message = err.Error() } else { message = ""; screen = "tasks-preview" }
			case keyQuit: screen, cursor, message = "home", 0, ""
			}

		case "tasks-preview":
			switch pressed {
			case keyYes:
				t.Close()
				fmt.Print(tasks.Preview(taskPlan, manager))
				fmt.Println("\nExecuting selected tasks. Completed changes are not automatically rolled back.")
				err = tasks.Execute(taskPlan, manager, info)
				if err != nil { fmt.Fprintf(os.Stderr, "\nTask execution failed: %v\n", err) } else { fmt.Println("\nTask execution completed.") }
				waitForEnter()
				return err
			case keyNo, keyQuit: screen = "tasks"
			}

		case "desktop":
			switch pressed {
			case keyUp: cursor = (cursor - 1 + 2) % 2
			case keyDown: cursor = (cursor + 1) % 2
			case keyEnter:
				if cursor == 0 {
					themeReturnScreen = "desktop"
					screen, cursor = "themes", 0
				} else {
					screen = "desktop-preview"
				}
			case keyQuit: screen, cursor = "home", 0
			}

		case "desktop-preview":
			switch pressed {
			case keyYes:
				t.Close()
				fmt.Println("LNXForge · GNOME desktop utilities")
				err = toolbox.InstallDesktopTools(info, manager)
				if err != nil { fmt.Fprintf(os.Stderr, "\nDesktop customization failed: %v\n", err) } else { fmt.Println("\nGNOME Tweaks and Extension Manager installed.") }
				waitForEnter()
				return err
			case keyNo, keyQuit: screen, cursor = "desktop", 0
			}

		case "toolbox":
			switch pressed {
			case keyUp: cursor = (cursor - 1 + 5) % 5
			case keyDown: cursor = (cursor + 1) % 5
			case keyEnter:
				actions := []string{"virtualization", "security", "hardware-check", "hardware", "devtools"}
				if cursor >= 0 && cursor < len(actions) {
					toolboxAction = actions[cursor]
					if toolboxAction == "hardware-check" {
						t.Close()
						fmt.Print(toolbox.HardwareReport())
						waitForEnter()
						return nil
					}
					screen = "toolbox-preview"
				}
			case keyQuit: screen, cursor = "home", 0
			}

		case "toolbox-preview":
			switch pressed {
			case keyYes:
				t.Close()
				switch toolboxAction {
				case "virtualization":
					fmt.Println("LNXForge · Installing QEMU / KVM / libvirt")
					err = toolbox.InstallBundle("virtualization", manager)
					if err == nil { err = toolbox.ConfigureVirtualization() }
				case "security":
					fmt.Println("LNXForge · Installing authorized security lab tools")
					err = toolbox.InstallBundle("security", manager)
				case "hardware":
					fmt.Println("LNXForge · Installing hardware diagnostics")
					err = toolbox.InstallBundle("hardware", manager)
				case "devtools":
					fmt.Println("LNXForge · Installing developer utilities")
					err = toolbox.InstallAllDeveloperTools(manager)
				default:
					err = fmt.Errorf("unknown toolbox action %q", toolboxAction)
				}
				if err != nil { fmt.Fprintf(os.Stderr, "\nOperation failed: %v\n", err) } else { fmt.Println("\nOperation completed.") }
				if toolboxAction == "virtualization" { fmt.Println("Log out and back in if your user was added to the libvirt/kvm groups.") }
				waitForEnter()
				return err
			case keyNo, keyQuit: screen, cursor = "toolbox", 0
			}

		case "update":
			switch pressed {
			case keyYes:
				if !manager.Available() { screen = "home"; continue }
				t.Close()
				fmt.Println("LNXForge · Updating system packages")
				err = manager.Update()
				if err != nil { fmt.Fprintf(os.Stderr, "\nUpdate failed: %v\n", err) } else { fmt.Println("\nSystem update completed.") }
				waitForEnter()
				return err
			case keyNo, keyQuit: screen, cursor = "home", 0
			}

		case "system", "doctor", "about":
			if pressed == keyQuit || pressed == keyEnter { screen, cursor = "home", 0 }
		}
	}
}

func newTerminal() (*terminal, error) {
	return newTerminalWithOptions(Options{})
}

func newTerminalWithOptions(options Options) (*terminal, error) {
	info, err := os.Stdin.Stat()
	if err != nil || info.Mode()&os.ModeCharDevice == 0 { return nil, fmt.Errorf("stdin is not an interactive terminal") }
	stty, err := exec.LookPath("stty")
	if err != nil { return nil, fmt.Errorf("stty was not found") }
	if !options.SizeBypass {
		sizeBytes, sizeErr := exec.Command(stty, "size").Output()
		if sizeErr != nil { return nil, fmt.Errorf("could not read terminal size (use --size-bypass to override): %w", sizeErr) }
		dimensions := strings.Fields(string(sizeBytes))
		if len(dimensions) != 2 { return nil, fmt.Errorf("could not parse terminal size; use --size-bypass to override") }
		rows, rowErr := strconv.Atoi(dimensions[0])
		columns, colErr := strconv.Atoi(dimensions[1])
		if rowErr != nil || colErr != nil { return nil, fmt.Errorf("could not parse terminal size; use --size-bypass to override") }
		if rows < 24 || columns < 80 { return nil, fmt.Errorf("terminal is %dx%d; LNXForge needs at least 80x24 (use --size-bypass to override)", columns, rows) }
	}
	stateCommand := exec.Command(stty, "-g")
	stateCommand.Stdin = os.Stdin
	stateBytes, err := stateCommand.Output()
	if err != nil { return nil, fmt.Errorf("could not read terminal settings: %w", err) }
	state := strings.TrimSpace(string(stateBytes))
	rawCommand := exec.Command(stty, "raw", "-echo", "opost", "onlcr")
	rawCommand.Stdin = os.Stdin
	if err := rawCommand.Run(); err != nil { return nil, fmt.Errorf("could not enable interactive terminal mode: %w", err) }
	t := &terminal{state: state, reader: bufio.NewReader(os.Stdin), active: true, sizeBypass: options.SizeBypass}
	fmt.Print("\x1b[?1049h\x1b[?25l")
	return t, nil
}

func (t *terminal) Close() {
	if t == nil || !t.active { return }
	fmt.Print("\x1b[?25h\x1b[?1049l")
	restoreCommand := exec.Command("stty", t.state)
	restoreCommand.Stdin = os.Stdin
	_ = restoreCommand.Run()
	t.active = false
}

func (t *terminal) ReadLine(prompt string) (string, error) {
	t.Close()
	fmt.Print(prompt)
	line, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && line == "" { return "", err }
	fresh, terminalErr := newTerminalWithOptions(Options{SizeBypass: t.sizeBypass})
	if terminalErr != nil { return strings.TrimSpace(line), terminalErr }
	*t = *fresh
	return strings.TrimSpace(line), nil
}

func (t *terminal) ReadKey() (key, error) {
	value, err := t.reader.ReadByte()
	if err != nil { return keyOther, err }
	switch value {
	case 3: return keyCtrlC, nil
	case 13, 10: return keyEnter, nil
	case ' ': return keySpace, nil
	case 'q', 'Q': return keyQuit, nil
	case 's', 'S': return keyInstall, nil
	case 'y', 'Y': return keyYes, nil
	case 'n', 'N': return keyNo, nil
	case 'p', 'P': return keySave, nil
	case 'd', 'D': return keyDelete, nil
	case 'a', 'A': return keyApply, nil
	case 'l', 'L': return keySelectAll, nil
	case '/': return keySearch, nil
	case '[': return keyCategoryPrev, nil
	case ']': return keyCategoryNext, nil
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

func (t *terminal) render(screen, version string, info system.Info, manager pkgmgr.Manager, cursor int, profiles []pkgmgr.Profile, stackSelected []bool, appCatalog []apps.App, appSelected []bool, themeCatalog []themes.Theme, themeSelected string, cleanupCandidates []debloat.Candidate, cleanupSelected []bool, savedProfiles []profile.Manifest, selectedProfile int, toolboxAction string, taskCatalog []tasks.Task, taskSelected map[string]bool, taskCategory string, taskQuery string, taskPlan tasks.Plan, message string) {
	fmt.Print("\x1b[2J\x1b[H")
	cyan := "\x1b[38;2;95;210;222m"
	muted := "\x1b[38;2;139;151;160m"
	white := "\x1b[38;2;235;240;242m"
	green := "\x1b[38;2;123;211;159m"
	red := "\x1b[38;2;232;125;125m"
	reset := "\x1b[0m"
	fmt.Printf("%s╭──────────────────────────────────────────────────────────────────────╮%s\n", muted, reset)
	fmt.Printf("%s│%s  %sLNXFORGE%s  %s· Linux workstation control center%s                 %s│%s\n", muted, reset, cyan, reset, muted, reset, muted, reset)
	fmt.Printf("%s│%s  %sYour Linux. Your stack. Your control.%s                    %s%8s%s %s│%s\n", muted, reset, white, reset, muted, version, muted, muted, reset)
	fmt.Printf("%s╰──────────────────────────────────────────────────────────────────────╯%s\n", muted, reset)
	fmt.Printf("  %s%s%s  ·  %s%s%s  ·  %s%s%s\n\n", cyan, info.PrettyName, reset, muted, info.Desktop, reset, muted, manager.Kind, reset)
	if message != "" { fmt.Printf("  %s%s%s\n\n", red, message, reset) }

	switch screen {
	case "home":
		fmt.Printf("  %sCONTROL CENTER%s\n\n", cyan, reset)
		items := []string{"Guided developer setup", "Software catalog", "Unified task catalog (5 categories)", "Desktop customization", "Software debloater", "Workstation toolbox", "Workstation profiles", "Flutter / Android SDKs", "System overview", "Run diagnostics", "Update system packages", "About LNXForge", "Exit"}
		for index, item := range items {
			if index == cursor { fmt.Printf("  %s❯  %-64s%s\n", cyan, item, reset) } else { fmt.Printf("     %s\n", item) }
		}
		fmt.Printf("\n  %s↑/↓ Navigate   Enter Select   q Quit%s\n", muted, reset)



	case "tasks":
		visibleTasks := filterTasks(taskCatalog, taskCategory, taskQuery)
		fmt.Printf("  %sUNIFIED TASK CATALOG%s\n\n", cyan, reset)
		fmt.Printf("  Category: %s  ·  Search: %s  ·  Selected: %d\n", taskCategory, value(taskQuery), len(taskSelected))
		fmt.Printf("  %sCategories: [ / ] cycle   / search   l select all visible   s preview selection%s\n\n", muted, reset)
		limit := 16
		start := 0
		if cursor >= limit { start = cursor - limit + 1 }
		end := min(len(visibleTasks), start+limit)
		for index := start; index < end; index++ {
			item := visibleTasks[index]
			pointer, mark, color := "  ", "[ ]", white
			if index == cursor { pointer = cyan + "❯ " + reset }
			if taskSelected[item.ID] { mark, color = "[✓]", green }
			flags := ""
			if item.Flags != "" { flags = " · " + item.Flags }
			fmt.Printf("  %s%s %s%-34s%s %s%s%s\n", pointer, mark, color, item.Name, reset, muted, item.Category+flags, reset)
		}
		if len(visibleTasks) == 0 { fmt.Printf("  %sNo matching tasks. Press / to change search.%s\n", muted, reset) }
		fmt.Printf("\n  %sShowing %d-%d of %d tasks%s\n", muted, start+1, end, len(visibleTasks), reset)
		if len(visibleTasks) > 0 && cursor < len(visibleTasks) {
			item := visibleTasks[cursor]
			fmt.Printf("\n  %s%s%s\n  %s\n", white, item.Name, reset, item.Description)
			fmt.Printf("  %sID: %s · Multi-select: %t · Automation safe: %t%s\n", muted, item.ID, item.MultiSelect, item.AutomationSafe, reset)
		}
		fmt.Printf("\n  %s↑/↓ Move   Space/Enter Select   [/] Category   / Search   l Select all   s Preview   q Back%s\n", muted, reset)

	case "tasks-preview":
		fmt.Printf("  %sTASK EXECUTION REVIEW%s\n\n", cyan, reset)
		fmt.Print(tasks.Preview(taskPlan, manager))
		fmt.Printf("\n  %sPress y to execute   n/q to return%s\n", cyan, reset)

	case "desktop":
		fmt.Printf("  %sDESKTOP CUSTOMIZATION%s\n\n", cyan, reset)
		fmt.Printf("  Detected desktop: %s\n", info.Desktop)
		fmt.Printf("  %sGTK theme packs are available on supported desktops. GNOME integration includes Tweaks and Extension Manager.%s\n\n", muted, reset)
		items := []string{"GTK themes (Yaru / WhiteSur / Fluent)", "Install GNOME Tweaks + Extension Manager"}
		for index, item := range items {
			if index == cursor { fmt.Printf("  %s❯  %s%s\n", cyan, item, reset) } else { fmt.Printf("     %s\n", item) }
		}
		fmt.Printf("\n  %sEnter Select   q Back%s\n", muted, reset)

	case "desktop-preview":
		fmt.Printf("  %sDESKTOP UTILITIES REVIEW%s\n\n", cyan, reset)
		fmt.Printf("  Desktop: %s\n  Tools: GNOME Tweaks + GNOME Extension Manager (Flathub).\n", info.Desktop)
		fmt.Printf("  %sAvailable only on GNOME. Existing themes and desktop settings will not be removed.%s\n", muted, reset)
		fmt.Printf("\n  %sPress y to install   n to go back%s\n", cyan, reset)

	case "toolbox":
		fmt.Printf("  %sWORKSTATION TOOLBOX%s\n\n", cyan, reset)
		items := []string{"Virtual machine setup (QEMU / KVM / libvirt)", "Authorized security lab (Nmap / Wireshark / tcpdump)", "Hardware diagnostics report", "Install hardware diagnostic utilities", "Developer tools (OpenCode CLI + Desktop / Hex / pnpm / Bun / Helix / gh)"}
		for index, item := range items {
			if index == cursor { fmt.Printf("  %s❯  %s%s\n", cyan, item, reset) } else { fmt.Printf("     %s\n", item) }
		}
		fmt.Printf("\n  %sSecurity tools are intended only for systems and networks you are authorized to test.%s\n", muted, reset)
		fmt.Printf("  %sEnter Select   q Back%s\n", muted, reset)

	case "toolbox-preview":
		fmt.Printf("  %sTOOLBOX INSTALLATION REVIEW%s\n\n", cyan, reset)
		switch toolboxAction {
		case "virtualization", "security", "hardware":
			bundleName := toolboxAction
			plan, err := toolbox.Plan(bundleName, manager.Kind)
			if err != nil {
				fmt.Printf("  %sUnable to create package plan: %v%s\n", red, err, reset)
			} else {
				fmt.Printf("  Package manager: %s\n  Packages: %s\n", manager.Kind, strings.Join(plan.Packages, ", "))
				if len(plan.Unsupported) > 0 { fmt.Printf("  %sUnavailable mappings: %s%s\n", muted, strings.Join(plan.Unsupported, ", "), reset) }
			}
			if toolboxAction == "virtualization" { fmt.Printf("\n  %sEnables libvirt and may add your user to libvirt/kvm groups. Log out and back in afterward.%s\n", muted, reset) }
			if toolboxAction == "security" { fmt.Printf("\n  %sOnly scan hosts and networks you own or have explicit permission to assess.%s\n", muted, reset) }
		case "devtools":
			fmt.Println("  Installs terminal tools, Helix, GitHub CLI, pnpm, Bun, OpenCode CLI + Desktop and Hex.")
			fmt.Printf("  %sDownloads official user-level installers for runtime tools; native packages may ask for administrator access.%s\n", muted, reset)
		}
		fmt.Printf("\n  %sPress y to install   n to go back%s\n", cyan, reset)

	case "setup":
		fmt.Printf("  %sGUIDED DEVELOPER SETUP%s\n", cyan, reset)
		fmt.Printf("  %sChoose stacks. Essentials are selected by default; other selections can be saved into profiles.%s\n\n", muted, reset)
		for index, item := range profiles {
			marker, color := "[ ]", white
			if stackSelected[index] { marker, color = "[✓]", green }
			pointer := "  "
			if index == cursor { pointer = cyan + "❯ " + reset }
			fmt.Printf("  %s%s %s%s\n", pointer, marker, color, item.Name+reset)
		}
		if len(profiles) > 0 {
			fmt.Printf("\n  %s%s%s\n", white, profiles[cursor].Description, reset)
			if profiles[cursor].Note != "" { fmt.Printf("  %sNote: %s%s\n", muted, profiles[cursor].Note, reset) }
		}
		fmt.Printf("  %s%d profiles selected%s\n", muted, countSelected(stackSelected), reset)
		fmt.Printf("\n  %sSpace/Enter Toggle   s Review installation   p Save profile   q Back%s\n", muted, reset)

	case "preview":
		plan := pkgmgr.BuildPlan(selectedProfileIDs(profiles, stackSelected), manager.Kind)
		fmt.Printf("  %sINSTALLATION REVIEW%s\n\n", cyan, reset)
		fmt.Printf("  Package manager: %s\n", manager.Kind)
		fmt.Printf("  Selected profiles: %s\n\n", strings.Join(profileNames(profiles, stackSelected), ", "))
		fmt.Printf("  %sPackages to install%s\n", white, reset)
		for _, name := range plan.Packages { fmt.Printf("    · %s\n", name) }
		if len(plan.Unsupported) > 0 { fmt.Printf("\n  %sNot available in this adapter: %s%s\n", muted, strings.Join(plan.Unsupported, ", "), reset) }
		fmt.Printf("\n  %sCommand preview%s\n  %s\n", white, reset, manager.InstallPreview(plan.Packages))
		fmt.Printf("\n  %sThis changes system packages and may request administrator access.%s\n", muted, reset)
		fmt.Printf("\n  %sPress y to install   n to go back%s\n", cyan, reset)

	case "apps":
		fmt.Printf("  %sAPPLICATION CATALOG · FLATHUB%s\n\n", cyan, reset)
		for index, item := range appCatalog {
			pointer, mark, color := "  ", "[ ]", white
			if index == cursor { pointer = cyan + "❯ " + reset }
			if appSelected[index] { mark, color = "[✓]", green }
			fmt.Printf("  %s%s %s%-23s%s %s%s\n", pointer, mark, color, item.Name, reset, muted, item.Category)
		}
		fmt.Printf("\n  %sSelected: %s%s\n", muted, strings.Join(selectedAppNames(appCatalog, appSelected), ", "), reset)
		fmt.Printf("\n  %sSpace/Enter Toggle   l Select all   s Review install   q Back%s\n", muted, reset)

	case "apps-preview":
		fmt.Printf("  %sAPPLICATION INSTALLATION REVIEW%s\n\n", cyan, reset)
		for _, id := range selectedAppIDs(appCatalog, appSelected) { fmt.Printf("  · %s\n", id) }
		fmt.Printf("\n  %sApps install per-user from Flathub. Existing app data is not modified.%s\n", muted, reset)
		fmt.Printf("\n  %sPress y to install   n to go back%s\n", cyan, reset)

	case "themes":
		fmt.Printf("  %sOPTIONAL GTK THEME PACKS%s\n\n", cyan, reset)
		for index, item := range themeCatalog {
			pointer := "  "
			if index == cursor { pointer = cyan + "❯ " + reset }
			fmt.Printf("  %s%-12s %-22s %s\n", pointer, item.ID, item.Style, item.Name)
			fmt.Printf("       %s\n", muted+item.Description+reset)
		}
		fmt.Printf("\n  %sYaru · WhiteSur (macOS-inspired) · Fluent (Windows-inspired)%s\n", muted, reset)
		fmt.Printf("  %sTheme packs affect GTK styling, not the complete desktop shell.%s\n", muted, reset)
		fmt.Printf("\n  %sEnter or s Select   q Back%s\n", muted, reset)

	case "themes-preview":
		fmt.Printf("  %sTHEME INSTALLATION REVIEW%s\n\n", cyan, reset)
		fmt.Printf("  Selected: %s\n  Desktop: %s\n\n", themeSelected, info.Desktop)
		fmt.Printf("  %sUpstream theme source installers will run as your user and install assets under ~/.themes.%s\n", muted, reset)
		fmt.Printf("  %sThe desktop setting is only changed for supported GTK environments.%s\n", muted, reset)
		fmt.Printf("\n  %sPress y to install and apply   n to go back%s\n", cyan, reset)

	case "debloat":
		fmt.Printf("  %sSOFTWARE DEBLOATER%s\n", cyan, reset)
		fmt.Printf("  %sSystem packages are orphan candidates. Flatpak apps are listed for manual review only.%s\n\n", muted, reset)
		if len(cleanupCandidates) == 0 { fmt.Printf("  %sNo cleanup candidates found, or scan returned no results.%s\n", muted, reset) }
		limit := len(cleanupCandidates)
		if limit > 14 { limit = 14 }
		for index := 0; index < limit; index++ {
			item := cleanupCandidates[index]
			pointer, mark, color := "  ", "[ ]", white
			if index == cursor { pointer = cyan + "❯ " + reset }
			if cleanupSelected[index] { mark, color = "[✓]", green }
			fmt.Printf("  %s%s %s%-8s%s %s\n", pointer, mark, color, item.Source, reset, item.Name)
		}
		if len(cleanupCandidates) > limit { fmt.Printf("  %s... %d more candidates; use CLI scan for full list%s\n", muted, len(cleanupCandidates)-limit, reset) }
		fmt.Printf("\n  %sSelected: %d%s\n", muted, countSelected(cleanupSelected), reset)
		fmt.Printf("\n  %sSpace/Enter Toggle   s Review removal   q Back%s\n", muted, reset)

	case "debloat-preview":
		fmt.Printf("  %sREMOVAL REVIEW%s\n\n", cyan, reset)
		for _, item := range selectedCandidates(cleanupCandidates, cleanupSelected) { fmt.Printf("  %-8s %s\n", item.Source, item.Name) }
		fmt.Printf("\n  %sOnly the selected candidates will be removed. Package dependencies are not bulk-autoremoved.%s\n", muted, reset)
		fmt.Printf("  %sFlatpak application data is retained by default.%s\n", muted, reset)
		fmt.Printf("\n  %sPress y to remove   n to go back%s\n", cyan, reset)

	case "profiles":
		fmt.Printf("  %sWORKSTATION PROFILES%s\n\n", cyan, reset)
		if len(savedProfiles) == 0 { fmt.Printf("  %sNo saved profiles yet. Save current workstation selections with p.%s\n", muted, reset) }
		for index, item := range savedProfiles {
			pointer := "  "
			if index == cursor { pointer = cyan + "❯ " + reset }
			fmt.Printf("  %s%-24s %d stack(s) · %d app(s)\n", pointer, item.Name, len(item.Stacks), len(item.Applications))
		}
		fmt.Printf("\n  %sSave captures selected stacks, apps, the chosen GTK theme, current shell and installed SDKs.%s\n", muted, reset)
		fmt.Printf("  %sEnter Inspect   p Save current setup   d Delete selected   q Back%s\n", muted, reset)

	case "profile-detail":
		fmt.Printf("  %sPROFILE DETAILS%s\n\n", cyan, reset)
		if selectedProfile >= 0 && selectedProfile < len(savedProfiles) {
			item := savedProfiles[selectedProfile]
			fmt.Printf("  Name: %s\n  Created: %s\n  Updated: %s\n", item.Name, item.CreatedAt.Format(timeFormat), item.UpdatedAt.Format(timeFormat))
			fmt.Printf("  Stacks: %s\n  Applications: %s\n  Theme: %s\n  Shell: %s\n  Flutter: %t\n  Android: %t\n",
				strings.Join(item.Stacks, ", "), strings.Join(item.Applications, ", "), value(item.Theme), value(item.Shell), item.Flutter, item.Android)
		}
		fmt.Printf("\n  %sPress a to apply   d to delete   Enter/q to return%s\n", muted, reset)

	case "profile-apply-preview":
		fmt.Printf("  %sPROFILE APPLICATION REVIEW%s\n\n", cyan, reset)
		if selectedProfile >= 0 && selectedProfile < len(savedProfiles) {
			item := savedProfiles[selectedProfile]
			plan, err := workstation.PrepareProfile(item, manager, info)
			if err != nil {
				fmt.Printf("  %sPreflight failed: %v%s\n", red, err, reset)
			} else {
				fmt.Printf("  Profile: %s\n", item.Name)
				fmt.Printf("  System packages: %s\n", strings.Join(plan.Packages.Packages, ", "))
				fmt.Printf("  Applications: %s\n", strings.Join(plan.Applications, ", "))
				fmt.Printf("  Theme: %s · Shell preference: %s\n", value(plan.Theme), value(plan.Shell))
				fmt.Printf("  Flutter: %t · Android: %t\n", plan.Flutter, plan.Android)
				for _, note := range plan.Notes { fmt.Printf("  %sNote: %s%s\n", muted, note, reset) }
				fmt.Printf("\n  %sActions run sequentially. Failure does not roll back earlier installations.%s\n", muted, reset)
				fmt.Printf("\n  %sPress y to apply   n/q to return%s\n", cyan, reset)
			}
		}

	case "sdk":
		fmt.Printf("  %sFLUTTER & ANDROID SDK MANAGER%s\n\n", cyan, reset)
		items := []string{"Install / update Flutter stable", "Install Google Android CLI + SDK", "Update Android SDK packages", "Create medium_phone emulator", "List Android emulators", "Start an Android emulator"}
		for index, item := range items {
			if index == cursor { fmt.Printf("  %s❯  %s%s\n", cyan, item, reset) } else { fmt.Printf("     %s\n", item) }
		}
		fmt.Printf("\n  %sAndroid SDK: %s%s\n", muted, sdk.AndroidSDKPath(), reset)
		fmt.Printf("  %sEnter Select   q Back%s\n", muted, reset)

	case "sdk-flutter-preview", "sdk-android-preview", "sdk-android-update-preview", "sdk-emulator-create-preview":
		fmt.Printf("  %sSDK OPERATION REVIEW%s\n\n", cyan, reset)
		switch screen {
		case "sdk-flutter-preview": fmt.Printf("  Install official Flutter stable per-user; verify archive SHA-256; configure Flutter Android SDK path if present.\n")
		case "sdk-android-preview": fmt.Printf("  Install Google Android CLI locally; install API 36, build tools 36.0.0, emulator, platform tools, command-line tools and Google APIs system image.\n  SDK directory: %s\n", sdk.AndroidSDKPath())
		case "sdk-android-update-preview": fmt.Printf("  Update installed Android SDK packages using Google's Android CLI.\n")
		case "sdk-emulator-create-preview": fmt.Printf("  Create a medium_phone Android Virtual Device.\n")
		}
		fmt.Printf("\n  %sPress y to continue   n to go back%s\n", cyan, reset)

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
		_, flatpakErr := exec.LookPath("flatpak")
		showCheck("Flatpak", flatpakErr == nil, "application catalog backend")
		showCheck("Shell detection", info.Shell != "Unknown", info.Shell)
		fmt.Printf("\n  %sSDK details: run lnxforge sdk doctor%s\n", muted, reset)
		fmt.Printf("\n  %sPress Enter or q to return%s\n", muted, reset)

	case "update":
		fmt.Printf("  %sSYSTEM UPDATE%s\n\n", cyan, reset)
		fmt.Printf("  Native system package upgrade command:\n\n  %s\n", manager.UpdatePreview())
		fmt.Printf("\n  %sThis can upgrade many packages and may request administrator access.%s\n", muted, reset)
		fmt.Printf("\n  %sPress y to continue   n to cancel%s\n", cyan, reset)

	case "about":
		fmt.Printf("  %sABOUT LNXFORGE%s\n\n", cyan, reset)
		fmt.Printf("  A user-controlled Linux workstation and developer environment manager.\n\n")
		fmt.Printf("  · Cross-distro package adapters\n  · Stack and application catalogs\n  · Optional GTK themes\n  · Persistent workstation profiles\n  · Reviewed software cleanup\n  · Flutter and Android SDK automation\n")
		fmt.Printf("\n  %shttps://github.com/icrmahin/LNXForge%s\n", cyan, reset)
		fmt.Printf("\n  %sPress Enter or q to return%s\n", muted, reset)
	}
}

func filterTasks(items []tasks.Task, category, query string) []tasks.Task {
	filtered := tasks.Search(items, query)
	if category == "" || category == "All" { return filtered }
	var result []tasks.Task
	for _, item := range filtered { if item.Category == category { result = append(result, item) } }
	return result
}

const timeFormat = "2006-01-02 15:04 UTC"

func confirmInShell(prompt string) bool {
	fmt.Print(prompt)
	answer, err := bufio.NewReader(os.Stdin).ReadString('\n')
	if err != nil && answer == "" { return false }
	answer = strings.ToLower(strings.TrimSpace(answer))
	return answer == "y" || answer == "yes"
}

func waitForEnter() {
	fmt.Print("\nPress Enter to return to the shell...")
	_, _ = bufio.NewReader(os.Stdin).ReadString('\n')
}

func buildCurrentManifest(name string, profiles []pkgmgr.Profile, stackSelected []bool, appCatalog []apps.App, appSelected []bool, theme string, info system.Info) profile.Manifest {
	manifest := profile.Manifest{
		Name: strings.TrimSpace(name),
		Stacks: selectedProfileIDs(profiles, stackSelected),
		Applications: selectedAppIDs(appCatalog, appSelected),
		Theme: theme,
	}
	switch strings.ToLower(info.Shell) {
	case "bash", "zsh", "fish":
		manifest.Shell = strings.ToLower(info.Shell)
	}
	if _, err := os.Stat(filepath.Join(sdk.CurrentFlutterPath(), "bin", "flutter")); err == nil {
		manifest.Flutter = true
	}
	if _, err := os.Stat(filepath.Join(sdk.AndroidSDKPath(), "platform-tools")); err == nil {
		manifest.Android = true
	}
	return manifest
}

func selectedProfileIDs(items []pkgmgr.Profile, selected []bool) []string {
	var ids []string
	for index, item := range items { if index < len(selected) && selected[index] { ids = append(ids, item.ID) } }
	return ids
}

func selectedAppIDs(items []apps.App, selected []bool) []string {
	var ids []string
	for index, item := range items { if index < len(selected) && selected[index] { ids = append(ids, item.ID) } }
	return ids
}

func selectedAppNames(items []apps.App, selected []bool) []string {
	var names []string
	for index, item := range items { if index < len(selected) && selected[index] { names = append(names, item.Name) } }
	return names
}

func selectedCandidates(items []debloat.Candidate, selected []bool) []debloat.Candidate {
	var result []debloat.Candidate
	for index, item := range items { if index < len(selected) && selected[index] { result = append(result, item) } }
	return result
}

func profileNames(items []pkgmgr.Profile, selected []bool) []string {
	var names []string
	for index, item := range items { if index < len(selected) && selected[index] { names = append(names, item.Name) } }
	if len(names) == 0 { return []string{"None"} }
	return names
}

func countSelected(selected []bool) int {
	count := 0
	for _, value := range selected { if value { count++ } }
	return count
}

func showCheck(label string, ok bool, detail string) {
	marker := "\x1b[31m✗\x1b[0m"
	if ok { marker = "\x1b[32m✓\x1b[0m" }
	fmt.Printf("  %s %-24s %s\n", marker, label, detail)
}

func value(text string) string {
	if strings.TrimSpace(text) == "" { return "Not set" }
	return text
}
