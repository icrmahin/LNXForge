package pkgmgr

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

type Manager struct {
	Kind string
	Path string
}

func New(kind, path string) Manager {
	return Manager{Kind: strings.ToLower(kind), Path: path}
}

func (m Manager) Available() bool {
	return m.Path != "" && m.Kind != "not detected"
}

func (m Manager) InstallPreview(packages []string) string {
	if len(packages) == 0 { return "No supported packages in this selection." }
	prefix := m.privilegePrefix()
	args := m.installArgs(packages)
	return strings.Join(append(prefix, append([]string{m.Path}, args...)...), " ")
}

func (m Manager) UpdatePreview() string {
	prefix := m.privilegePrefix()
	var commands [][]string
	switch m.Kind {
	case "apt": commands = [][]string{{m.Path, "update"}, {m.Path, "upgrade", "-y"}}
	case "dnf": commands = [][]string{{m.Path, "upgrade", "-y"}}
	case "pacman": commands = [][]string{{m.Path, "-Syu", "--noconfirm"}}
	case "zypper": commands = [][]string{{m.Path, "--non-interactive", "refresh"}, {m.Path, "--non-interactive", "update", "-y"}}
	case "apk": commands = [][]string{{m.Path, "update"}, {m.Path, "upgrade"}}
	case "xbps": commands = [][]string{{m.Path, "-Syu"}}
	case "eopkg": commands = [][]string{{m.Path, "upgrade", "-y"}}
	default: return "No supported package manager detected."
	}
	var rendered []string
	for _, command := range commands {
		rendered = append(rendered, strings.Join(append(append([]string{}, prefix...), command...), " "))
	}
	return strings.Join(rendered, " && ")
}

func (m Manager) Install(packages []string) error {
	if !m.Available() { return errors.New("no supported package manager is available") }
	if len(packages) == 0 { return errors.New("there are no installable packages in this selection") }
	switch m.Kind {
	case "apt":
		if err := m.run(m.Path, "update"); err != nil { return fmt.Errorf("refreshing APT package metadata: %w", err) }
	case "zypper":
		if err := m.run(m.Path, "--non-interactive", "refresh"); err != nil { return fmt.Errorf("refreshing Zypper repositories: %w", err) }
	case "apk":
		if err := m.run(m.Path, "update"); err != nil { return fmt.Errorf("refreshing APK repositories: %w", err) }
	case "xbps":
		if err := m.run(m.Path, "-S"); err != nil { return fmt.Errorf("synchronizing XBPS repositories: %w", err) }
	}
	if err := m.run(m.Path, m.installArgs(packages)...); err != nil {
		return fmt.Errorf("installing packages: %w", err)
	}
	return nil
}

func (m Manager) Update() error {
	if !m.Available() { return errors.New("no supported package manager is available") }
	switch m.Kind {
	case "apt":
		if err := m.run(m.Path, "update"); err != nil { return fmt.Errorf("refreshing APT package metadata: %w", err) }
		return wrap("upgrading system packages", m.run(m.Path, "upgrade", "-y"))
	case "dnf":
		return wrap("upgrading system packages", m.run(m.Path, "upgrade", "-y"))
	case "pacman":
		return wrap("upgrading system packages", m.run(m.Path, "-Syu", "--noconfirm"))
	case "zypper":
		if err := m.run(m.Path, "--non-interactive", "refresh"); err != nil { return fmt.Errorf("refreshing Zypper repositories: %w", err) }
		return wrap("upgrading system packages", m.run(m.Path, "--non-interactive", "update", "-y"))
	case "apk":
		if err := m.run(m.Path, "update"); err != nil { return fmt.Errorf("refreshing APK repositories: %w", err) }
		return wrap("upgrading system packages", m.run(m.Path, "upgrade"))
	case "xbps":
		return wrap("upgrading system packages", m.run(m.Path, "-Syu"))
	case "eopkg":
		return wrap("upgrading system packages", m.run(m.Path, "upgrade", "-y"))
	default: return fmt.Errorf("unsupported package manager: %s", m.Kind)
	}
}

func (m Manager) installArgs(packages []string) []string {
	args := make([]string, 0, len(packages)+4)
	switch m.Kind {
	case "apt": args = append(args, "install", "-y", "--no-install-recommends")
	case "dnf": args = append(args, "install", "-y")
	case "pacman":
		// Arch requires a full upgrade alongside installs to avoid unsupported partial upgrades.
		args = append(args, "-Syu", "--needed", "--noconfirm")
	case "zypper": args = append(args, "--non-interactive", "install", "-y")
	case "apk": args = append(args, "add", "--no-cache")
	case "xbps": args = append(args, "install", "-Sy")
	case "eopkg": args = append(args, "install", "-y")
	}
	return append(args, packages...)
}

func (m Manager) run(name string, args ...string) error {
	return m.runProgram(name, args...)
}

func (m Manager) runProgram(program string, args ...string) error {
	path, err := exec.LookPath(program)
	if err != nil && strings.ContainsRune(program, os.PathSeparator) {
		path = program
		err = nil
	}
	if err != nil {
		return fmt.Errorf("locating %s: %w", program, err)
	}
	prefix := m.privilegePrefix()
	if len(prefix) > 0 {
		command := exec.Command(prefix[0], append(prefix[1:], append([]string{path}, args...)...)...)
		command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
		return command.Run()
	}
	command := exec.Command(path, args...)
	command.Stdin, command.Stdout, command.Stderr = os.Stdin, os.Stdout, os.Stderr
	return command.Run()
}

func (m Manager) privilegePrefix() []string {
	if os.Geteuid() == 0 { return nil }
	if path, err := exec.LookPath("sudo"); err == nil { return []string{path} }
	if path, err := exec.LookPath("doas"); err == nil { return []string{path} }
	return []string{"sudo"}
}

func wrap(action string, err error) error {
	if err != nil { return fmt.Errorf("%s: %w", action, err) }
	return nil
}

func (m Manager) PreviewRemove(packages []string) (string, error) {
	if !m.Available() {
		return "", errors.New("no supported package manager is available")
	}
	if len(packages) == 0 {
		return "", errors.New("no packages were selected for removal")
	}
	args, err := m.removePreviewArgs(packages)
	if err != nil {
		return "", err
	}
	command := exec.Command(m.Path, args...)
	output, runErr := command.CombinedOutput()
	preview := strings.TrimSpace(string(output))
	// DNF's --assumeno intentionally aborts the transaction after displaying
	// its solved transaction. That non-zero exit is expected for a successful preview.
	if runErr != nil && !(m.Kind == "dnf" && strings.Contains(strings.ToLower(preview), "operation aborted")) {
		return preview, fmt.Errorf("could not simulate package removal: %w", runErr)
	}
	if preview == "" {
		return "", errors.New("package manager returned an empty removal preview")
	}
	return preview, nil
}

func (m Manager) removePreviewArgs(packages []string) ([]string, error) {
	args := append([]string{}, packages...)
	switch m.Kind {
	case "apt":
		args = append([]string{"-s", "remove", "--"}, args...)
	case "dnf":
		args = append([]string{"remove", "--assumeno", "--setopt=clean_requirements_on_remove=False"}, args...)
	case "pacman":
		args = append([]string{"-R", "--print"}, args...)
	case "zypper":
		args = append([]string{"--non-interactive", "remove", "--dry-run"}, args...)
	default:
		return nil, fmt.Errorf("removal preview is not supported for package manager %q", m.Kind)
	}
	return args, nil
}

func (m Manager) RemovePackages(packages []string) error {
	if !m.Available() { return errors.New("no supported package manager is available") }
	if len(packages) == 0 { return errors.New("no packages were selected for removal") }
	args := append([]string{}, packages...)
	switch m.Kind {
	case "apt":
		args = append([]string{"remove", "-y"}, args...)
	case "dnf":
		// Do not automatically remove newly-unused dependencies during a reviewed
		// cleanup operation. The user selected the exact package candidates.
		args = append([]string{"remove", "-y", "--setopt=clean_requirements_on_remove=False"}, args...)
	case "pacman":
		args = append([]string{"-R", "--noconfirm"}, args...)
	case "zypper":
		args = append([]string{"--non-interactive", "remove", "-y"}, args...)
	case "apk":
		args = append([]string{"del"}, args...)
	case "xbps":
		return wrap("removing selected packages", m.runProgram("xbps-remove", append([]string{"-R"}, args...)...))
	case "eopkg":
		args = append([]string{"remove", "-y"}, args...)
	default:
		return fmt.Errorf("removal is not supported for package manager %q", m.Kind)
	}
	if err := m.run(m.Path, args...); err != nil { return fmt.Errorf("removing selected packages: %w", err) }
	return nil
}
