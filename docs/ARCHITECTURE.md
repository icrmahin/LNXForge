# LNXForge architecture

LNXForge is a persistent Linux workstation manager. The CLI is the entry point; capabilities are separated into modules so distribution and desktop-specific behavior do not leak into stack definitions.

## Current structure

```text
cmd/lnxforge/          CLI entry point
internal/app/          Command routing and output
internal/system/       Distribution, desktop, shell and host detection
internal/pkgmgr/       Native package-manager adapters and stack package plans
internal/tui/          Keyboard-driven terminal control center
install.sh             Binary bootstrap installer
.github/workflows/     Test and tagged-release automation
```

## Operating principles

1. Detect the host before planning changes.
2. Keep distribution-specific package names inside package-manager data, not in the UI.
3. Keep desktop environment detection separate from package-manager selection.
4. Build a declarative plan, show it to the user, then execute only after confirmation.
5. Keep modules optional; a headless host can use system, doctor and update commands without desktop customization.
6. Do not remove software or overwrite user configuration without a dedicated review and recovery workflow.

## Initial adapters

- APT: Debian-family systems.
- DNF: Fedora and RHEL-family systems.
- Pacman: Arch-family systems. Installs include a full system upgrade to avoid partial upgrades.
- Zypper: openSUSE/SUSE systems.

## Next boundaries

Future modules should implement narrow interfaces:

- `desktop`: detect capabilities and apply desktop-specific changes only when supported.
- `shell`: install shell tools and manage user-level configuration with backups.
- `catalog`: install browsers, editors and applications using a preference order such as native package, Flatpak, then vendor repository.
- `runtime`: install and manage language runtimes and SDKs independently from system packages.
- `profiles`: store desired state as versioned, portable manifests.
- `debloat`: inventory installed applications, identify dependency impact, produce a dry-run removal plan and require explicit approval.

No future module should silently assume GNOME, Bash, system-wide installation or a particular distribution.
