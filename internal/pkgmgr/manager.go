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
	if m.Kind == "apt" {
		if err := m.run(m.Path, "update"); err != nil { return fmt.Errorf("refreshing APT package metadata: %w", err) }
	}
	if m.Kind == "zypper" {
		if err := m.run(m.Path, "--non-interactive", "refresh"); err != nil { return fmt.Errorf("refreshing Zypper repositories: %w", err) }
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
	}
	return append(args, packages...)
}

func (m Manager) run(name string, args ...string) error {
	prefix := m.privilegePrefix()
	if len(prefix) > 0 {
		name = prefix[0]
		args = append(prefix[1:], append([]string{m.Path}, args...)...)
	} else { name = m.Path }
	command := exec.Command(name, args...)
	command.Stdin = os.Stdin
	command.Stdout = os.Stdout
	command.Stderr = os.Stderr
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

func (m Manager) RemovePackages(packages []string) error {
	if !m.Available() { return errors.New("no supported package manager is available") }
	if len(packages) == 0 { return errors.New("no packages were selected for removal") }
	args := append([]string{}, packages...)
	switch m.Kind {
	case "apt":
		args = append([]string{"remove", "-y"}, args...)
	case "dnf":
		args = append([]string{"remove", "-y"}, args...)
	case "pacman":
		args = append([]string{"-R", "--noconfirm"}, args...)
	case "zypper":
		args = append([]string{"--non-interactive", "remove", "-y"}, args...)
	default:
		return fmt.Errorf("removal is not supported for package manager %q", m.Kind)
	}
	if err := m.run(m.Path, args...); err != nil { return fmt.Errorf("removing selected packages: %w", err) }
	return nil
}
