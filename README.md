# LNXForge

### Forge your Linux workstation.

LNXForge is a persistent, user-controlled Linux workstation manager for developers. Detect your distribution, desktop environment and shell, then configure development stacks, applications, optional GTK themes, software cleanup, portable workstation profiles and Flutter/Android SDKs from one terminal interface.

[![CI](https://github.com/icrmahin/LNXForge/actions/workflows/ci.yml/badge.svg)](https://github.com/icrmahin/LNXForge/actions/workflows/ci.yml)

## Install

The standalone installer downloads a published Linux binary, verifies its SHA-256 checksum, and installs it under `~/.local/bin`.

```sh
curl -fsSL https://raw.githubusercontent.com/icrmahin/LNXForge/main/install.sh | sh
```

The bootstrap installer requires a published GitHub Release. The first release has not been published yet. Build from source in the meantime:

```sh
git clone https://github.com/icrmahin/LNXForge.git
cd LNXForge
make check
make build
install -Dm755 dist/lnxforge ~/.local/bin/lnxforge
```

Targets Linux x86_64 and AArch64. Interactive mode requires a real terminal and `stty`; command-line operations can run without a desktop session.

## Start

```sh
lnxforge
```

Install once, then use the persistent `lnxforge` command. Navigate with arrow keys, Enter, Space, and `q`.

## Development stacks

Combine multiple profiles. LNXForge resolves distribution-specific package names, deduplicates the package plan and shows it before installation.

| Stack | Included tools |
| --- | --- |
| Developer essentials | Git, curl, wget, certificates, archive utilities and native build tools |
| JavaScript / TypeScript | Node.js and npm |
| Next.js / React | Node.js and npm prerequisites |
| Expo / React Native | Node.js, OpenJDK and Android platform tools |
| Python | Python 3, pip and virtual-environment support |
| Rust | Rust compiler and Cargo |
| Go | Go toolchain |
| Flutter / Android | Native prerequisites, OpenJDK and Android platform tools |
| Containers / DevOps | Podman, jq, ripgrep and fzf |

pnpm, Bun and other user-level runtime managers are not currently installed by the stack catalog.

## Application catalog

Applications are installed per-user from Flathub. Catalog entries include Firefox, Brave, Chromium, Google Chrome, Vivaldi, Visual Studio Code, VSCodium, Zed, Neovim, Sublime Text and Obsidian.

```sh
lnxforge apps list
lnxforge apps installed
lnxforge apps install org.mozilla.firefox dev.zed.Zed
lnxforge apps remove org.mozilla.firefox
```

Publisher and support status varies by app. The Flathub Visual Studio Code build is a community Flatpak repackaging and is not supported by Microsoft. Review the app's Flathub details before installation. Flatpak removal retains app data by default.

## Optional desktop themes

Theme packs style GTK applications; they are not complete desktop-shell replacements.

| Theme ID | Visual direction | Automatic GTK application |
| --- | --- | --- |
| `yaru` | Ubuntu-inspired | GNOME, Budgie, Cinnamon, MATE, XFCE |
| `whitesur` | macOS-inspired | GNOME, Budgie, Cinnamon, MATE, XFCE |
| `fluent` | Windows-inspired | GNOME, Budgie, Cinnamon, MATE, XFCE |

WhiteSur and Fluent source archives are pinned to upstream commit IDs. Yaru uses verified native package mappings; Arch requires an installed AUR helper. KDE Plasma and other environments can run LNXForge, but their desktop theme is not changed automatically.

```sh
lnxforge themes list
lnxforge themes install yaru
lnxforge themes install whitesur
lnxforge themes install fluent
lnxforge themes apply yaru
```

## Software debloating

The cleanup module is intentionally conservative:

- System candidates are limited to packages the native package manager identifies as orphaned or unneeded.
- Installed Flatpak apps are listed as manual-review candidates; they are not automatically classified as bloat.
- Native package removals are simulated before confirmation. Review the resulting transaction, not only the selected package names.
- Selected candidates are rescanned immediately before removal.
- Flatpak app data is retained by default.
- No blanket purge or automatic desktop-environment removal is performed.

```sh
lnxforge debloat scan
lnxforge debloat remove --system=old-package
lnxforge debloat remove --flatpak=org.example.Application
```

Orphan detection depends on native package-manager tooling. DNF scanning may require `repoquery`.

## Persistent workstation profiles

Versioned JSON manifests live under the user's XDG configuration directory (typically `~/.config/lnxforge/profiles`). Profiles store stacks, application IDs, theme and shell preferences, and Flutter/Android selections.

```sh
lnxforge profile save frontend --stacks=essentials,javascript,nextjs --apps=org.mozilla.firefox,dev.zed.Zed --shell=zsh
lnxforge profile list
lnxforge profile show frontend
lnxforge profile export frontend ./frontend.json
lnxforge profile import ./frontend.json
lnxforge profile apply frontend
lnxforge profile delete frontend
```

Profile application validates the complete manifest before making changes. Actions then run sequentially; already-completed installations are not rolled back if a later action fails. Import refuses to overwrite an existing profile. Shell preference is saved as metadata only; login-shell switching is not automated yet.

## Flutter and Android SDK automation

Flutter stable is downloaded from Google's official release manifest and SHA-256 verified before extraction. It is installed per-user under `~/.local/share/lnxforge/flutter`.

Google's Android CLI is installed per-user. Android SDK packages are installed under `~/Android/Sdk`: platform tools, emulator, API 36, build tools 36.0.0, command-line tools and a Google APIs system image. LNXForge writes an `~/.androidrc` file to select this SDK and disable Android CLI usage metrics. Bash, Zsh and Fish environment files receive an idempotent managed block. Flutter is configured to use the Android SDK when both are installed.

```sh
lnxforge sdk doctor
lnxforge sdk flutter install
lnxforge sdk android install
lnxforge sdk android update
lnxforge sdk emulator create medium_phone
lnxforge sdk emulator list
lnxforge sdk emulator start medium_phone
```

Linux emulator acceleration requires KVM. Without it, emulator performance may be poor or startup may fail for some images.

## Supported system adapters

| Package manager | Distribution families |
| --- | --- |
| APT | Debian, Ubuntu and derivatives |
| DNF | Fedora, RHEL and derivatives |
| Pacman | Arch Linux and derivatives |
| Zypper | openSUSE and SUSE |

Desktop and shell detection are independent of package-manager selection. The TUI can run in GNOME, KDE Plasma, XFCE, Cinnamon, MATE, Budgie, LXQt, Hyprland, Sway and other terminal environments. Optional GTK theme application has a narrower supported-desktop matrix, listed above.

## Commands

| Command | Action |
| --- | --- |
| `lnxforge` | Open the TUI |
| `lnxforge setup` | Guided developer setup |
| `lnxforge system` | Show system details |
| `lnxforge doctor` | Run diagnostics |
| `lnxforge update` | Preview and confirm native system updates |
| `lnxforge apps ...` | Manage Flathub apps |
| `lnxforge themes ...` | Manage GTK theme packs |
| `lnxforge debloat ...` | Scan and remove reviewed cleanup candidates |
| `lnxforge profile ...` | Manage portable workstation profiles |
| `lnxforge sdk ...` | Manage Flutter and Android SDKs |
| `lnxforge version` | Print version |
| `lnxforge help` | Show help |

## Safety model

- Native package operations require explicit confirmation.
- Installation and removal plans are shown before execution.
- Flatpak apps are installed per-user.
- Theme source archives are pinned to known commits and installed as the current user.
- Profiles are validated before application; imports do not overwrite.
- Official SDK archive checksums are verified when provided by the upstream release manifest.
- LNXForge does not run bulk software purges or silently change the login shell.

## Development

Requirements: Go 1.26+ and a Linux terminal with `stty` for interactive mode.

```sh
make check
make build
go test -race ./...
```

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md), [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md).

## License

MIT. See [LICENSE](LICENSE).
