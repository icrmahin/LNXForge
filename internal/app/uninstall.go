package app

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func runUninstall(args []string) int {
	force := false
	for _, arg := range args {
		switch arg {
		case "--yes", "-y":
			force = true
		default:
			fmt.Fprintf(os.Stderr, "Unknown uninstall option: %s\\nUsage: lnx uninstall [--yes]\\n", arg)
			return 2
		}
	}

	executable, err := os.Executable()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not locate the running LNXForge executable: %v\\n", err)
		return 1
	}
	binaryPath, aliasPath, err := resolveInstallPaths(executable)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Could not safely identify the LNXForge installation: %v\\n", err)
		return 1
	}

	fmt.Println("LNXForge · Uninstall")
	fmt.Printf("  Executable: %s\\n", binaryPath)
	if isLNXAlias(aliasPath, binaryPath) {
		fmt.Printf("  Alias:      %s\\n", aliasPath)
	}
	fmt.Println("\\nYour profiles, SDKs, themes, Flatpak apps and system packages will be kept.")
	if !force && !confirm("Remove LNXForge? [y/N] ") {
		fmt.Println("Cancelled.")
		return 0
	}

	if err := removeInstallFiles(binaryPath, aliasPath); err != nil {
		fmt.Fprintf(os.Stderr, "Uninstall incomplete: %v\\n", err)
		return 1
	}
	fmt.Println("LNXForge has been removed. User data and developer tools were left untouched.")
	return 0
}

func resolveInstallPaths(executable string) (string, string, error) {
	resolved, err := filepath.EvalSymlinks(executable)
	if err != nil {
		return "", "", fmt.Errorf("resolve executable path: %w", err)
	}
	resolved, err = filepath.Abs(resolved)
	if err != nil {
		return "", "", fmt.Errorf("make executable path absolute: %w", err)
	}
	if filepath.Base(resolved) != "lnxforge" {
		return "", "", fmt.Errorf("running executable is %q, not an installed lnxforge binary", filepath.Base(resolved))
	}
	return resolved, filepath.Join(filepath.Dir(resolved), "lnx"), nil
}

func isLNXAlias(aliasPath, binaryPath string) bool {
	target, err := os.Readlink(aliasPath)
	if err != nil {
		return false
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(aliasPath), target)
	}
	resolvedTarget, err := filepath.EvalSymlinks(target)
	if err != nil {
		return filepath.Clean(target) == filepath.Clean(binaryPath)
	}
	resolvedBinary, err := filepath.EvalSymlinks(binaryPath)
	if err != nil {
		return false
	}
	return filepath.Clean(resolvedTarget) == filepath.Clean(resolvedBinary)
}

func removeInstallFiles(binaryPath, aliasPath string) error {
	if info, err := os.Lstat(aliasPath); err == nil {
		if info.Mode()&os.ModeSymlink != 0 && isLNXAlias(aliasPath, binaryPath) {
			if err := os.Remove(aliasPath); err != nil {
				return fmt.Errorf("remove lnx alias: %w", err)
			}
		} else {
			fmt.Printf("Leaving unrelated path untouched: %s\\n", aliasPath)
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("inspect lnx alias: %w", err)
	}

	if err := os.Remove(binaryPath); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("remove lnxforge executable: %w", err)
	}
	return nil
}

func uninstallCommand(args []string) bool {
	for _, arg := range args {
		if strings.TrimSpace(arg) != "" {
			return false
		}
	}
	return true
}
