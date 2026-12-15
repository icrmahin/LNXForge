package themes

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/icrmahin/LNXForge/internal/pkgmgr"
	"github.com/icrmahin/LNXForge/internal/system"
)

type Theme struct {
	ID          string
	Name        string
	Style       string
	Source      string
	Description string
}

var catalog = []Theme{
	{ID: "yaru", Name: "Yaru", Style: "Ubuntu-inspired", Source: "Ubuntu community theme packages", Description: "Yaru GTK and icon theme."},
	{ID: "whitesur", Name: "WhiteSur", Style: "macOS-inspired", Source: "https://github.com/vinceliuice/WhiteSur-gtk-theme", Description: "WhiteSur dark GTK theme. Does not replace the desktop shell or dock."},
	{ID: "fluent", Name: "Fluent", Style: "Windows-inspired", Source: "https://github.com/vinceliuice/Fluent-gtk-theme", Description: "Fluent dark GTK theme. Does not replace the desktop shell or taskbar."},
}

func Catalog() []Theme {
	result := make([]Theme, len(catalog))
	copy(result, catalog)
	return result
}

func ValidateInstall(id string, info system.Info, manager pkgmgr.Manager) error {
	found := false
	for _, theme := range catalog {
		if theme.ID == id { found = true; break }
	}
	if !found { return fmt.Errorf("unknown theme %q", id) }
	if err := requireGTKDesktop(info.Desktop); err != nil { return err }
	if id == "yaru" {
		switch manager.Kind {
		case "apt", "dnf":
			return nil
		case "pacman":
			if _, err := exec.LookPath("yay"); err == nil { return nil }
			if _, err := exec.LookPath("paru"); err == nil { return nil }
			return errors.New("Yaru on Arch requires an installed AUR helper (yay or paru)")
		default:
			return fmt.Errorf("Yaru is not mapped to a verified package for %q", manager.Kind)
		}
	}
	return nil
}

func Install(id string, info system.Info, manager pkgmgr.Manager) error {
	if err := ValidateInstall(id, info, manager); err != nil { return err }
	var selected Theme
	for _, theme := range catalog {
		if theme.ID == id { selected = theme; break }
	}

	switch selected.ID {
	case "yaru":
		if err := installYaru(manager); err != nil { return err }
	case "whitesur":
		if err := installUpstreamTheme(
			"https://github.com/vinceliuice/WhiteSur-gtk-theme/archive/d5782652d412137e26fb8ff55b55a5572e4c6995.zip",
			"WhiteSur-gtk-theme-d5782652d412137e26fb8ff55b55a5572e4c6995", "WhiteSur GTK theme",
			[]string{"--dest", filepath.Join(userHome(), ".themes"), "--name", "WhiteSur", "--color", "dark", "--darker", "--silent-mode"},
		); err != nil { return err }
	case "fluent":
		if err := installUpstreamTheme(
			"https://github.com/vinceliuice/Fluent-gtk-theme/archive/7a49a464b0188c340101c52965c18190b1c694cf.zip",
			"Fluent-gtk-theme-7a49a464b0188c340101c52965c18190b1c694cf", "Fluent GTK theme",
			[]string{"--dest", filepath.Join(userHome(), ".themes"), "--name", "Fluent", "--color", "dark", "--theme", "blue"},
		); err != nil { return err }
	}

	return Apply(id, info)
}

func installYaru(manager pkgmgr.Manager) error {
	switch manager.Kind {
	case "apt":
		return manager.Install([]string{"yaru-theme-gtk", "yaru-theme-icon"})
	case "dnf":
		return manager.Install([]string{"yaru-theme"})
	case "pacman":
		helper, err := exec.LookPath("yay")
		if err != nil { helper, err = exec.LookPath("paru") }
		if err != nil { return errors.New("Yaru is not in the official Arch repositories. Install an AUR helper (yay or paru) first, then retry.") }
		command := exec.Command(helper, "-S", "--needed", "yaru-gtk-theme", "yaru-icon-theme")
		command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
		return command.Run()
	case "zypper":
		return errors.New("Yaru is not currently mapped to a verified package in the openSUSE adapter.")
	default:
		return fmt.Errorf("Yaru installation is not supported for package manager %q", manager.Kind)
	}
}

func installUpstreamTheme(url, rootName, label string, args []string) error {
	if _, err := exec.LookPath("bash"); err != nil { return errors.New("bash is required to run the upstream GTK theme installer") }
	if _, err := exec.LookPath("tar"); err != nil { return errors.New("tar is required") }

	deps := pkgmgr.ThemeBuildDependencies(system.Detect().PackageManager)
	if len(deps) > 0 {
		detected := system.Detect()
		manager := pkgmgr.New(detected.PackageManager, detected.PackageManagerPath)
		if err := manager.Install(deps); err != nil { return fmt.Errorf("installing GTK theme build dependencies: %w", err) }
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil { return err }
	response, err := http.DefaultClient.Do(request)
	if err != nil { return fmt.Errorf("downloading %s source: %w", label, err) }
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK { return fmt.Errorf("downloading %s source: HTTP %s", label, response.Status) }

	tempDir, err := os.MkdirTemp("", "lnxforge-theme-*")
	if err != nil { return err }
	defer os.RemoveAll(tempDir)
	archivePath := filepath.Join(tempDir, "theme.zip")
	file, err := os.Create(archivePath)
	if err != nil { return err }
	const maxArchive = 180 << 20
	written, copyErr := io.Copy(file, io.LimitReader(response.Body, maxArchive+1))
	closeErr := file.Close()
	if copyErr != nil { return copyErr }
	if closeErr != nil { return closeErr }
	if written > maxArchive { return fmt.Errorf("%s source archive exceeds the 180 MiB safety limit", label) }

	if err := extractZip(archivePath, tempDir); err != nil { return fmt.Errorf("extracting %s source: %w", label, err) }
	sourceDir := filepath.Join(tempDir, rootName)
	installer := filepath.Join(sourceDir, "install.sh")
	if _, err := os.Stat(installer); err != nil { return fmt.Errorf("%s source archive did not contain its expected installer", label) }

	command := exec.Command("bash", append([]string{installer}, args...)...)
	command.Dir = sourceDir
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := command.Run(); err != nil { return fmt.Errorf("%s upstream installer failed: %w", label, err) }
	return nil
}

func extractZip(archivePath, destination string) error {
	reader, err := zip.OpenReader(archivePath)
	if err != nil { return err }
	defer reader.Close()
	var total int64
	const maxExpanded = 500 << 20
	for _, item := range reader.File {
		if item.FileInfo().IsDir() { continue }
		total += int64(item.UncompressedSize64)
		if total > maxExpanded { return errors.New("theme archive exceeds the 500 MiB expanded-size safety limit") }
		clean := filepath.Clean(filepath.FromSlash(item.Name))
		if clean == "." || filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
			return fmt.Errorf("unsafe archive path: %s", item.Name)
		}
		target := filepath.Join(destination, clean)
		if !strings.HasPrefix(target, filepath.Clean(destination)+string(os.PathSeparator)) {
			return fmt.Errorf("unsafe archive destination: %s", item.Name)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil { return err }
		source, err := item.Open()
		if err != nil { return err }
		mode := item.Mode().Perm() & 0o755
		if mode == 0 { mode = 0o644 }
		out, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, mode)
		if err != nil { source.Close(); return err }
		_, copyErr := io.Copy(out, source)
		source.Close()
		closeErr := out.Close()
		if copyErr != nil { return copyErr }
		if closeErr != nil { return closeErr }
	}
	return nil
}

func Apply(id string, info system.Info) error {
	themeName := map[string]string{"yaru": "Yaru-dark", "whitesur": "WhiteSur-Dark", "fluent": "Fluent-Dark"}[id]
	if themeName == "" { return fmt.Errorf("unknown theme %q", id) }
	if !themeExists(themeName) { return fmt.Errorf("theme assets %q were not found in ~/.themes or /usr/share/themes", themeName) }

	desktop := strings.ToLower(info.Desktop)
	switch {
	case strings.Contains(desktop, "gnome"), strings.Contains(desktop, "budgie"):
		if err := exec.Command("gsettings", "set", "org.gnome.desktop.interface", "gtk-theme", themeName).Run(); err != nil { return fmt.Errorf("applying GTK theme with gsettings: %w", err) }
		_ = exec.Command("gsettings", "set", "org.gnome.desktop.interface", "color-scheme", "prefer-dark").Run()
		if id == "yaru" { _ = exec.Command("gsettings", "set", "org.gnome.desktop.interface", "icon-theme", "Yaru").Run() }
	case strings.Contains(desktop, "cinnamon"):
		if err := exec.Command("gsettings", "set", "org.cinnamon.desktop.interface", "gtk-theme", themeName).Run(); err != nil { return fmt.Errorf("applying Cinnamon GTK theme: %w", err) }
		if id == "yaru" { _ = exec.Command("gsettings", "set", "org.cinnamon.desktop.interface", "icon-theme", "Yaru").Run() }
	case strings.Contains(desktop, "mate"):
		if err := exec.Command("gsettings", "set", "org.mate.interface", "gtk-theme", themeName).Run(); err != nil { return fmt.Errorf("applying MATE GTK theme: %w", err) }
	case strings.Contains(desktop, "xfce"):
		if err := exec.Command("xfconf-query", "-c", "xsettings", "-p", "/Net/ThemeName", "-n", "-t", "string", "-s", themeName).Run(); err != nil { return fmt.Errorf("applying XFCE GTK theme: %w", err) }
	case strings.Contains(desktop, "kde"), strings.Contains(desktop, "plasma"):
		return errors.New("theme assets are installed, but LNXForge does not change KDE Plasma's desktop theme yet; GTK applications can be configured separately in Plasma System Settings")
	default:
		return fmt.Errorf("theme assets are installed, but automatic application is not implemented for desktop %q", info.Desktop)
	}
	return nil
}

func requireGTKDesktop(desktop string) error {
	lower := strings.ToLower(desktop)
	if strings.Contains(lower, "gnome") || strings.Contains(lower, "budgie") || strings.Contains(lower, "cinnamon") ||
		strings.Contains(lower, "mate") || strings.Contains(lower, "xfce") {
		return nil
	}
	if strings.Contains(lower, "kde") || strings.Contains(lower, "plasma") {
		return errors.New("GTK themes may be installed for GTK applications, but a KDE Plasma theme adapter is not available yet")
	}
	return fmt.Errorf("automatic GTK theme installation requires a supported desktop environment; detected %q", desktop)
}

func themeExists(name string) bool {
	home := userHome()
	for _, dir := range []string{
		filepath.Join(home, ".themes", name),
		filepath.Join(home, ".local", "share", "themes", name),
		filepath.Join("/usr/share/themes", name),
	} {
		if info, err := os.Stat(dir); err == nil && info.IsDir() { return true }
	}
	return false
}

func userHome() string {
	home, err := os.UserHomeDir()
	if err != nil { return "." }
	return home
}
