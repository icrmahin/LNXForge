package debloat

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"

	"github.com/icrmahin/LNXForge/internal/apps"
	"github.com/icrmahin/LNXForge/internal/pkgmgr"
)

type Candidate struct {
	Name   string
	Source string
	Reason string
}

var aptRemovalLine = regexp.MustCompile(`^Remv\s+([^\s]+)`)

func Scan(manager pkgmgr.Manager) ([]Candidate, error) {
	if !manager.Available() { return nil, errors.New("no supported package manager was detected") }
	var candidates []Candidate
	var err error
	switch manager.Kind {
	case "apt":
		candidates, err = scanAPT(manager.Path)
	case "dnf":
		candidates, err = scanDNF(manager.Path)
	case "pacman":
		candidates, err = scanPacman(manager.Path)
	case "zypper":
		candidates, err = scanZypper(manager.Path)
	default:
		err = fmt.Errorf("orphan-package scanning is not supported for %q", manager.Kind)
	}
	if err != nil { return nil, err }
	if flatpakApps, flatpakErr := apps.Installed(); flatpakErr == nil {
		for _, app := range flatpakApps {
			candidates = append(candidates, Candidate{Name: app.ID, Source: "flatpak", Reason: "Installed Flatpak application; review manually before removal."})
		}
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].Source == candidates[j].Source { return candidates[i].Name < candidates[j].Name }
		return candidates[i].Source < candidates[j].Source
	})
	return candidates, nil
}

func scanAPT(path string) ([]Candidate, error) {
	output, err := exec.Command(path, "-s", "autoremove").CombinedOutput()
	if err != nil { return nil, fmt.Errorf("APT autoremove simulation failed: %s: %w", strings.TrimSpace(string(output)), err) }
	return parseAPTOutput(string(output)), nil
}

func scanDNF(path string) ([]Candidate, error) {
	// repoquery --unneeded is read-only. If the optional repoquery command is unavailable,
	// fail explicitly rather than guessing at DNF's autoremove transaction.
	output, err := exec.Command(path, "repoquery", "--unneeded", "--qf", "%{name}").CombinedOutput()
	if err != nil { return nil, fmt.Errorf("DNF could not query unneeded packages (repoquery may be unavailable): %s", strings.TrimSpace(string(output))) }
	var result []Candidate
	for _, line := range strings.Split(string(output), "\n") {
		name := strings.TrimSpace(line)
		if name == "" || strings.Contains(name, " ") { continue }
		result = append(result, Candidate{Name: name, Source: "system", Reason: "DNF repoquery reports this package as unneeded."})
	}
	return result, nil
}

func scanPacman(path string) ([]Candidate, error) {
	output, err := exec.Command(path, "-Qtdq").CombinedOutput()
	if err != nil {
		// Pacman returns status 1 when it has no orphan packages.
		if len(strings.TrimSpace(string(output))) == 0 { return []Candidate{}, nil }
		return nil, fmt.Errorf("Pacman orphan query failed: %s", strings.TrimSpace(string(output)))
	}
	var result []Candidate
	for _, line := range strings.Split(string(output), "\n") {
		name := strings.TrimSpace(line)
		if name == "" { continue }
		result = append(result, Candidate{Name: name, Source: "system", Reason: "Pacman reports this package as an orphan dependency."})
	}
	return result, nil
}

func scanZypper(path string) ([]Candidate, error) {
	output, err := exec.Command(path, "--quiet", "packages", "--unneeded").CombinedOutput()
	if err != nil { return nil, fmt.Errorf("Zypper unneeded-package query failed: %s", strings.TrimSpace(string(output))) }
	var result []Candidate
	for _, line := range strings.Split(string(output), "\n") {
		if !strings.Contains(line, "|") { continue }
		fields := strings.Split(line, "|")
		if len(fields) < 3 { continue }
		name := strings.TrimSpace(fields[1])
		if name == "" || name == "Name" || strings.HasPrefix(name, "-") { continue }
		result = append(result, Candidate{Name: name, Source: "system", Reason: "Zypper lists this package as unneeded."})
	}
	return result, nil
}

func Remove(manager pkgmgr.Manager, selected []Candidate) error {
	if len(selected) == 0 { return errors.New("select at least one cleanup candidate") }
	latest, err := Scan(manager)
	if err != nil { return err }
	allowed := make(map[string]Candidate)
	for _, candidate := range latest { allowed[candidate.Source+":"+candidate.Name] = candidate }

	var packages, flatpaks []string
	seen := make(map[string]bool)
	for _, candidate := range selected {
		key := candidate.Source+":"+candidate.Name
		current, ok := allowed[key]
		if !ok { return fmt.Errorf("%q is no longer in the cleanup candidate list; rescan before removing", candidate.Name) }
		if seen[key] { continue }
		seen[key] = true
		switch current.Source {
		case "system": packages = append(packages, current.Name)
		case "flatpak": flatpaks = append(flatpaks, current.Name)
		default: return fmt.Errorf("unknown cleanup source %q", current.Source)
		}
	}
	if len(packages) > 0 {
		if err := manager.RemovePackages(packages); err != nil { return err }
	}
	if len(flatpaks) > 0 {
		if err := apps.Remove(flatpaks); err != nil { return err }
	}
	return nil
}

func RemoveFlatpaks(ids []string) error {
	return apps.Remove(ids)
}

func IsPackageCandidate(manager pkgmgr.Manager, name string) bool {
	items, err := Scan(manager)
	if err != nil { return false }
	for _, candidate := range items {
		if candidate.Source == "system" && candidate.Name == name { return true }
	}
	return false
}

func IsFlatpakInstalled(id string) bool {
	items, err := apps.Installed()
	if err != nil { return false }
	for _, app := range items { if app.ID == id { return true } }
	return false
}

func IsRoot() bool { return os.Geteuid() == 0 }

func parseAPTOutput(output string) []Candidate {
	var result []Candidate
	for _, line := range strings.Split(output, "\n") {
		match := aptRemovalLine.FindStringSubmatch(strings.TrimSpace(line))
		if len(match) == 2 {
			result = append(result, Candidate{
				Name: match[1], Source: "system",
				Reason: "APT marks this package as an automatically installed dependency that is no longer required.",
			})
		}
	}
	return result
}

func parseNames(output string) []string {
	var result []string
	for _, line := range strings.Split(output, "\n") {
		name := strings.TrimSpace(line)
		if name != "" { result = append(result, name) }
	}
	return result
}
