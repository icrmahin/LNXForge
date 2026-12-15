package apps

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/icrmahin/LNXForge/internal/pkgmgr"
)

const FlathubURL = "https://flathub.org/repo/flathub.flatpakrepo"

type App struct {
	ID          string
	Name        string
	Category    string
	Description string
}

var catalog = []App{
	{ID: "org.mozilla.firefox", Name: "Firefox", Category: "Browser", Description: "Open-source browser from Mozilla."},
	{ID: "com.brave.Browser", Name: "Brave", Category: "Browser", Description: "Privacy-focused Chromium-based browser."},
	{ID: "org.chromium.Chromium", Name: "Chromium", Category: "Browser", Description: "Open-source Chromium browser."},
	{ID: "com.google.Chrome", Name: "Google Chrome", Category: "Browser", Description: "Google Chrome stable browser."},
	{ID: "com.vivaldi.Vivaldi", Name: "Vivaldi", Category: "Browser", Description: "Customizable browser with workspaces, tab stacking and built-in productivity features."},
	{ID: "com.visualstudio.code", Name: "Visual Studio Code", Category: "Code editor", Description: "Community-packaged proprietary VS Code Flatpak; not supported by Microsoft."},
	{ID: "com.vscodium.codium", Name: "VSCodium", Category: "Code editor", Description: "Community-built, telemetry-free VS Code distribution."},
	{ID: "dev.zed.Zed", Name: "Zed", Category: "Code editor", Description: "High-performance collaborative code editor."},
	{ID: "io.neovim.nvim", Name: "Neovim", Category: "Code editor", Description: "Hyperextensible terminal-based text editor."},
	{ID: "com.sublimehq.SublimeText", Name: "Sublime Text", Category: "Code editor", Description: "Fast, lightweight text editor; continued use requires a license."},
	{ID: "md.obsidian.Obsidian", Name: "Obsidian", Category: "Productivity", Description: "Local-first notes and knowledge base."},
	{ID: "com.mattjakeman.ExtensionManager", Name: "Extension Manager", Category: "Desktop", Description: "Browse and manage GNOME Shell extensions."},
	{ID: "com.github.tchx84.Flatseal", Name: "Flatseal", Category: "Desktop", Description: "Manage Flatpak application permissions."},
	{ID: "org.videolan.VLC", Name: "VLC", Category: "Media", Description: "Cross-platform media player."},
	{ID: "org.gimp.GIMP", Name: "GIMP", Category: "Graphics", Description: "Raster image editor."},
	{ID: "org.inkscape.Inkscape", Name: "Inkscape", Category: "Graphics", Description: "Vector graphics editor."},
	{ID: "org.kde.krita", Name: "Krita", Category: "Graphics", Description: "Digital painting application."},
	{ID: "org.blender.Blender", Name: "Blender", Category: "Graphics", Description: "3D creation suite."},
	{ID: "org.libreoffice.LibreOffice", Name: "LibreOffice", Category: "Office", Description: "Office productivity suite."},
	{ID: "org.telegram.desktop", Name: "Telegram", Category: "Communication", Description: "Telegram desktop client."},
	{ID: "com.discordapp.Discord", Name: "Discord", Category: "Communication", Description: "Voice, video and text chat."},
	{ID: "org.signal.Signal", Name: "Signal", Category: "Communication", Description: "Private messaging desktop client."},
	{ID: "com.bitwarden.desktop", Name: "Bitwarden", Category: "Security", Description: "Password manager desktop client."},
	{ID: "io.podman_desktop.PodmanDesktop", Name: "Podman Desktop", Category: "Development", Description: "Graphical manager for containers and Kubernetes."},

	{ID: "com.valvesoftware.Steam", Name: "Steam", Category: "Gaming", Description: "PC game library and launcher. Game purchases and downloads are handled by Steam."},
	{ID: "com.heroicgameslauncher.hgl", Name: "Heroic Games Launcher", Category: "Gaming", Description: "Launcher for Epic Games, GOG and Amazon Prime libraries."},
	{ID: "net.lutris.Lutris", Name: "Lutris", Category: "Gaming", Description: "Game launcher and manager for native, Wine and emulated games."},
	{ID: "org.libretro.RetroArch", Name: "RetroArch", Category: "Gaming", Description: "Multi-system emulator frontend. No game ROMs or BIOS files are included."},
	{ID: "com.usebottles.bottles", Name: "Bottles", Category: "Gaming", Description: "Manage isolated Wine environments for Windows applications and games."},
	{ID: "com.vysp3r.ProtonPlus", Name: "ProtonPlus", Category: "Gaming", Description: "Manage compatibility tools for Steam and other game launchers."},
	{ID: "net.davidotek.pupgui2", Name: "ProtonUp-Qt", Category: "Gaming", Description: "Install and manage GE-Proton, Luxtorpeda and other compatibility tools."},
	{ID: "org.DolphinEmu.dolphin-emu", Name: "Dolphin Emulator", Category: "Gaming", Description: "GameCube and Wii emulator. No game images or BIOS files are included."},
	{ID: "net.pcsx2.PCSX2", Name: "PCSX2", Category: "Gaming", Description: "PlayStation 2 emulator. No game images or BIOS files are included."},
	{ID: "net.rpcs3.RPCS3", Name: "RPCS3", Category: "Gaming", Description: "PlayStation 3 emulator. No game images or BIOS files are included."},
	{ID: "io.mgba.mGBA", Name: "mGBA", Category: "Gaming", Description: "Game Boy Advance emulator. No game images are included."},
	{ID: "org.flycast.Flycast", Name: "Flycast", Category: "Gaming", Description: "Dreamcast and arcade emulator. No game images or BIOS files are included."},
	{ID: "com.obsproject.Studio", Name: "OBS Studio", Category: "Video", Description: "Video recording and live-streaming studio."},
	{ID: "org.ardour.Ardour", Name: "Ardour", Category: "Audio", Description: "Digital audio workstation and multitrack recorder."},
	{ID: "org.darktable.Darktable", Name: "darktable", Category: "Design", Description: "Photography workflow and RAW image processor."},
	{ID: "org.audacityteam.Audacity", Name: "Audacity", Category: "Audio", Description: "Multitrack audio editor and recorder."},
}

func Catalog() []App {
	result := make([]App, len(catalog))
	copy(result, catalog)
	return result
}

func Find(id string) (App, bool) {
	for _, app := range catalog {
		if app.ID == id { return app, true }
	}
	return App{}, false
}

func ValidateIDs(ids []string) error {
	_, err := validateIDs(ids)
	return err
}

func Install(ids []string, manager pkgmgr.Manager) error {
	ids, err := validateIDs(ids)
	if err != nil { return err }
	if _, err := exec.LookPath("flatpak"); err != nil {
		if !manager.Available() { return errors.New("Flatpak is not installed and no supported native package manager was detected") }
		if err := manager.Install([]string{"flatpak"}); err != nil { return fmt.Errorf("installing Flatpak: %w", err) }
	}
	if _, err := exec.LookPath("flatpak"); err != nil {
		return errors.New("Flatpak installation completed but the flatpak executable is still unavailable; open a new terminal and retry")
	}
	if err := exec.Command("flatpak", "remote-add", "--user", "--if-not-exists", "flathub", FlathubURL).Run(); err != nil {
		return fmt.Errorf("configuring the user Flathub remote: %w", err)
	}
	args := []string{"install", "--user", "--noninteractive", "flathub"}
	args = append(args, ids...)
	command := exec.Command("flatpak", args...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := command.Run(); err != nil { return fmt.Errorf("installing Flatpak applications: %w", err) }
	return nil
}

func Installed() ([]App, error) {
	if _, err := exec.LookPath("flatpak"); err != nil { return nil, errors.New("Flatpak is not installed") }
	output, err := exec.Command("flatpak", "list", "--app", "--columns=application,name").Output()
	if err != nil { return nil, fmt.Errorf("listing installed Flatpak applications: %w", err) }
	var result []App
	for _, line := range strings.Split(string(output), "\n") {
		fields := strings.SplitN(strings.TrimSpace(line), "\t", 2)
		if len(fields) == 0 || fields[0] == "" { continue }
		name := fields[0]
		if len(fields) > 1 && fields[1] != "" { name = fields[1] }
		result = append(result, App{ID: fields[0], Name: name, Category: "Installed Flatpak", Description: "Installed Flatpak application."})
	}
	return result, nil
}

func Remove(ids []string) error {
	ids = uniqueNonEmpty(ids)
	if len(ids) == 0 { return errors.New("select at least one Flatpak application") }
	installed, err := Installed()
	if err != nil { return err }
	present := make(map[string]bool)
	for _, app := range installed { present[app.ID] = true }
	for _, id := range ids {
		if !present[id] { return fmt.Errorf("%q is not currently installed as a Flatpak application", id) }
	}
	args := []string{"uninstall", "--noninteractive"}
	args = append(args, ids...)
	command := exec.Command("flatpak", args...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := command.Run(); err != nil { return fmt.Errorf("uninstalling Flatpak applications: %w", err) }
	return nil
}

func validateIDs(ids []string) ([]string, error) {
	ids = uniqueNonEmpty(ids)
	if len(ids) == 0 { return nil, errors.New("select at least one application") }
	allowed := make(map[string]bool)
	for _, app := range catalog { allowed[app.ID] = true }
	for _, id := range ids {
		if !allowed[id] { return nil, fmt.Errorf("application %q is not in the LNXForge catalog", id) }
	}
	return ids, nil
}

func uniqueNonEmpty(values []string) []string {
	seen := make(map[string]bool)
	var result []string
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value != "" && !seen[value] { seen[value] = true; result = append(result, value) }
	}
	return result
}
