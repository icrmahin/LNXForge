package workstation

import (
	"errors"
	"fmt"
	"strings"

	"github.com/icrmahin/LNXForge/internal/apps"
	"github.com/icrmahin/LNXForge/internal/pkgmgr"
	"github.com/icrmahin/LNXForge/internal/profile"
	"github.com/icrmahin/LNXForge/internal/sdk"
	"github.com/icrmahin/LNXForge/internal/system"
	"github.com/icrmahin/LNXForge/internal/themes"
)

type ProfilePlan struct {
	Packages     pkgmgr.Plan
	Applications []string
	Theme        string
	Shell        string
	Flutter      bool
	Android      bool
	Notes        []string
}

// PrepareProfile validates the entire manifest before any system changes begin.
func PrepareProfile(manifest profile.Manifest, manager pkgmgr.Manager, info system.Info) (ProfilePlan, error) {
	var result ProfilePlan
	if err := pkgmgr.ValidateProfileIDs(manifest.Stacks); err != nil {
		return result, err
	}
	if err := apps.ValidateIDs(manifest.Applications); err != nil && len(manifest.Applications) > 0 {
		return result, err
	}
	result.Packages = pkgmgr.BuildPlan(manifest.Stacks, manager.Kind)
	if len(result.Packages.Unsupported) > 0 {
		return result, fmt.Errorf("this distribution adapter cannot provide: %s", strings.Join(result.Packages.Unsupported, ", "))
	}
	if len(result.Packages.Packages) > 0 && !manager.Available() {
		return result, errors.New("the profile requires system packages but no supported package manager was detected")
	}

	if manifest.Theme != "" {
		if !manager.Available() {
			return result, errors.New("theme installation requires a supported native package manager")
		}
		if err := themes.ValidateInstall(manifest.Theme, info, manager); err != nil {
			return result, err
		}
		result.Theme = manifest.Theme
	}
	if manifest.Shell != "" {
		shell := strings.ToLower(strings.TrimSpace(manifest.Shell))
		switch shell {
		case "bash", "zsh", "fish":
			result.Shell = shell
			result.Notes = append(result.Notes, "Shell preference is saved in this profile; switching the user's login shell is not automated.")
		default:
			return result, fmt.Errorf("unsupported shell preference %q (supported: bash, zsh, fish)", manifest.Shell)
		}
	}
	if manifest.Android {
		if err := sdk.ValidateAndroidSupport(); err != nil { return result, err }
		result.Android = true
	}
	if manifest.Flutter {
		if err := sdk.ValidateFlutterSupport(); err != nil { return result, err }
		result.Flutter = true
	}
	result.Applications = append([]string(nil), manifest.Applications...)
	return result, nil
}

// ApplyProfile applies a prevalidated manifest. Operations run in sequence and are
// not transactional: already-completed installations remain if a later step fails.
func ApplyProfile(manifest profile.Manifest, manager pkgmgr.Manager, info system.Info) error {
	plan, err := PrepareProfile(manifest, manager, info)
	if err != nil { return err }
	if len(plan.Packages.Packages) > 0 {
		if err := manager.Install(plan.Packages.Packages); err != nil {
			return fmt.Errorf("installing profile system packages: %w", err)
		}
	}
	if len(plan.Applications) > 0 {
		if err := apps.Install(plan.Applications, manager); err != nil {
			return fmt.Errorf("installing profile applications: %w", err)
		}
	}
	if plan.Theme != "" {
		if err := themes.Install(plan.Theme, info, manager); err != nil {
			return fmt.Errorf("installing profile theme: %w", err)
		}
	}
	if plan.Android {
		if err := sdk.InstallAndroid(); err != nil {
			return fmt.Errorf("installing profile Android SDK: %w", err)
		}
	}
	if plan.Flutter {
		if err := sdk.InstallFlutter(); err != nil {
			return fmt.Errorf("installing profile Flutter SDK: %w", err)
		}
	}
	return nil
}
