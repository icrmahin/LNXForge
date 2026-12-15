# LNXForge

### Forge your Linux workstation.

LNXForge is a persistent, user-controlled Linux workstation manager for developers. Detect your distribution, desktop environment and shell, then configure development stacks, applications, optional GTK themes, software cleanup, portable workstation profiles and Flutter/Android SDKs from one terminal interface.

[![CI](https://github.com/icrmahin/LNXForge/actions/workflows/ci.yml/badge.svg)](https://github.com/icrmahin/LNXForge/actions/workflows/ci.yml)

## Install

**One-command installation** (Linux x86_64 / AArch64):

```sh
curl -fsSL https://raw.githubusercontent.com/icrmahin/LNXForge/main/install.sh | sh
```

The installer downloads the matching binary from GitHub Releases, verifies its SHA-256 checksum and installs it under `~/.local/bin`. It does not require root privileges, Go or Git. A published release is required; if no release is available yet, use the source build below.

Then start LNXForge with either command:

```sh
lnx
# or
lnxforge
```

See [Installation](docs/INSTALLATION.md) for pinned versions, custom install paths, upgrades, uninstall and source builds.

## What it does

- **Developer stacks:** essentials, JavaScript/TypeScript, Next.js/React, Expo/React Native, Python, Rust, Go, Flutter/Android and Containers/DevOps.
- **Unified task catalogue:** five searchable categories for Applications Setup, Gaming, Security, System Setup and Utilities, with multi-select and reviewed task execution.
- **Workstation toolbox:** QEMU/KVM virtualization, an authorized network-security lab, hardware diagnostics and developer utilities.
- **Application catalog:** browsers, editors, graphics, office, communication, media and desktop utilities via per-user Flathub installs. Install individual apps or the entire catalog.
- **Desktop customization:** Yaru, WhiteSur and Fluent GTK themes; GNOME Tweaks and Extension Manager on GNOME.
- **Software cleanup:** conservative orphan-package scanning and explicit, reviewed removals.
- **Workstation profiles:** save, export, import and apply reusable JSON workstation manifests.
- **SDK automation:** install and manage Flutter stable, Google Android command-line tools, Android SDK packages and emulators.
- **System and hardware diagnostics:** identify distribution, desktop, shell, architecture, package manager, CPU, memory, storage, PCI/USB devices and optional sensors.

## Supported Linux package managers

| Package manager | Distribution families |
| --- | --- |
| APT | Debian, Ubuntu and derivatives |
| DNF | Fedora, RHEL and derivatives |
| Pacman | Arch Linux and derivatives |
| Zypper | openSUSE and SUSE |
| APK | Alpine Linux |
| XBPS | Void Linux |
| eopkg | Solus |

Desktop and shell detection are independent of package-manager selection. The terminal interface can run in GNOME, KDE Plasma, XFCE, Cinnamon, MATE, Budgie, LXQt, Hyprland, Sway and other terminal environments. Automatic GTK theme application is narrower: GNOME, Budgie, Cinnamon, MATE and XFCE. LNXForge binaries target Linux x86_64 and AArch64.

## Unified task catalogue

The interactive task catalogue is inspired by Linutil’s data-driven five-tab model, but uses LNXForge’s native Go task handlers and package adapters. Search descriptions, filter categories, select compatible tasks and review package/application/action plans before execution. The catalogue is a curated port, not a one-to-one copy of every upstream shell script.

```sh
lnx tasks list
lnx tasks search gaming
lnx tasks preview app:com.valvesoftware.Steam gaming:runtime
lnx tasks run app:com.valvesoftware.Steam gaming:runtime
```

TUI controls: `[` / `]` cycle categories, `/` searches, Space selects, `l` selects all compatible tasks in the current view, and `s` opens the review screen. Tasks that change firewall rules, services, system configuration, or the OS itself require interactive review and cannot use confirmation bypass.

## Quick command reference

| Command | Action |
| --- | --- |
| `lnx` / `lnxforge` | Open the interactive control center |
| `lnxforge setup` | Guided developer setup |
| `lnxforge system` | Show detected system details |
| `lnxforge doctor` | Run environment diagnostics |
| `lnxforge update` | Preview and confirm native OS package updates |
| `lnxforge apps ...` / `lnx software ...` | Manage catalog Flatpak applications |
| `lnx apps install-all` | Install every catalog application from Flathub |
| `lnx vm setup` / `lnx vm doctor` | Configure and inspect QEMU/KVM virtualization |
| `lnx security install` | Install authorized network-analysis tools |
| `lnx hardware check` / `install-tools` | Inspect hardware and install diagnostic utilities |
| `lnx desktop ...` | Inspect desktop support, install GNOME tools and manage themes |
| `lnx devtools ...` | Install OpenCode CLI/Desktop, Hex, pnpm, Bun, Helix, GitHub CLI and terminal utilities |
| `lnxforge themes ...` | Install and apply GTK theme packs |
| `lnxforge debloat ...` | Scan and remove reviewed cleanup candidates |
| `lnxforge profile ...` | Manage workstation profiles |
| `lnxforge sdk ...` | Manage Flutter and Android SDKs |
| `lnxforge version` | Print the installed version |
| `lnx uninstall` | Remove LNXForge binaries and the `lnx` alias |
| `lnxforge help` | Show all CLI commands |

**Important:** `lnxforge update` updates the Linux operating system, not LNXForge. Re-run the installer to upgrade the LNXForge executable.

## Documentation

- [Documentation index](docs/README.md)
- [Installation, upgrade and uninstall](docs/INSTALLATION.md)
- [Complete user guide](docs/USER_GUIDE.md)
- [Troubleshooting](docs/TROUBLESHOOTING.md)
- [Architecture](docs/ARCHITECTURE.md)
- [Release process](docs/RELEASING.md)
- [Contributing](CONTRIBUTING.md)
- [Security policy](SECURITY.md)

## Safety and limitations

LNXForge previews system-changing plans and asks for confirmation. It does not silently bulk-purge packages or remove desktop environments. Flatpak apps are installed per-user and app data is retained on removal by default. Profiles are validated before application, but profile actions run sequentially and completed steps are not rolled back if a later step fails. Imported profiles should be reviewed before applying.

GTK theme packs are not full desktop-shell themes. Shell preferences in profiles do not switch the login shell. The stack catalog does not currently install pnpm or Bun. Android emulator acceleration requires KVM.

## Development

Requirements: Go 1.26+ and Make.

```sh
make check
make build
go test -race ./...
```

See [Architecture](docs/ARCHITECTURE.md) and [Contributing](CONTRIBUTING.md).

## License

MIT. See [LICENSE](LICENSE).
