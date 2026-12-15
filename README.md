# LNXForge

### Forge your Linux workstation.

A user-controlled workstation manager for developers. Detect your Linux system, choose the tools and stacks you need, and keep your setup manageable from one persistent CLI.

[![CI](https://github.com/icrmahin/LNXForge/actions/workflows/ci.yml/badge.svg)](https://github.com/icrmahin/LNXForge/actions/workflows/ci.yml)

## Install

The installer downloads a published Linux binary, verifies its SHA-256 checksum, and installs it to `~/.local/bin`.

```sh
curl -fsSL https://raw.githubusercontent.com/icrmahin/LNXForge/main/install.sh | sh
```

Or inspect the installer before running it:

```sh
curl -fsSLO https://raw.githubusercontent.com/icrmahin/LNXForge/main/install.sh
less install.sh
sh install.sh
```

LNXForge currently targets Linux `x86_64` and `aarch64`. The first public release must be published before the one-line installer can download a binary. Developers with Go 1.23 or newer can build from source in the meantime:

```sh
go install github.com/icrmahin/LNXForge/cmd/lnxforge@latest
```

## Start

```sh
lnxforge
```

LNXForge opens an interactive terminal control center. Install it once, then use the `lnxforge` command whenever you want to manage the workstation.

## Commands

| Command | Description |
| --- | --- |
| `lnxforge` | Open the interactive control center |
| `lnxforge setup` | Open guided developer setup |
| `lnxforge system` | Show detected distribution, desktop, shell and architecture |
| `lnxforge doctor` | Check system and package-manager capabilities |
| `lnxforge update` | Preview and confirm a native system package upgrade |
| `lnxforge version` | Print the installed version |
| `lnxforge help` | Show command help |

## First-release setup profiles

- **Developer essentials:** Git, curl, wget, certificates, archive tools and native build tools.
- **JavaScript / TypeScript:** Node.js and npm.
- **Next.js / React:** Node.js and npm prerequisites.
- **Expo / React Native:** Node.js, OpenJDK and Android platform tools.
- **Python:** Python 3, pip and virtual-environment support.
- **Rust:** Rust compiler and Cargo.
- **Go:** Go toolchain.
- **Flutter / Android:** Linux prerequisites, OpenJDK and Android platform tools. Flutter and Android SDKs are not installed in this first release.
- **Containers / DevOps:** Podman, jq, ripgrep and fzf.

Profiles can be combined. LNXForge deduplicates packages before showing the install preview.

## Supported system adapters

| Package manager | Distribution families | Status |
| --- | --- | --- |
| APT | Debian, Ubuntu and derivatives | Initial adapter |
| DNF | Fedora, RHEL and derivatives | Initial adapter |
| Pacman | Arch Linux and derivatives | Initial adapter |
| Zypper | openSUSE and SUSE | Initial adapter |

Desktop environment and shell detection are independent of package-manager support. The first release is designed to run in terminal sessions across GNOME, KDE Plasma, XFCE, Cinnamon, MATE, Budgie, LXQt, Hyprland, Sway and other environments. Desktop-specific customization is not part of the first release.

## Safety model

- Package operations use the host distribution's native package manager.
- The TUI shows the package list and command before installation.
- System updates require explicit confirmation.
- Administrative privileges are requested only when a system package operation needs them.
- LNXForge does not remove packages, overwrite desktop settings, or change the user's default shell in this release.
- On Arch Linux, package installation uses `pacman -Syu` to avoid unsupported partial upgrades.
- Unsupported package names are reported rather than silently translated to unrelated packages.

Always review the package preview before confirming a system change.

## Build from source

Requirements: Go 1.23+ and a Linux terminal with `stty` available for interactive mode.

```sh
git clone https://github.com/icrmahin/LNXForge.git
cd LNXForge
make test
make build
./dist/lnxforge
```

## Project direction

LNXForge is being developed as a modular workstation orchestrator, not an opinionated desktop distribution. The user chooses the desktop, shell, applications and development stacks.

Planned modules:

1. Declarative workstation profiles with export and restore.
2. Application catalog: browsers, editors, terminals and developer utilities.
3. Runtime managers for Node.js, pnpm, Bun, Flutter and Android SDKs.
4. Shell configuration for Bash, Zsh and Fish.
5. Optional desktop and appearance packs, isolated behind desktop adapters.
6. Software debloating with dependency analysis, exclusions, dry-run previews and rollback guidance.
7. System maintenance and self-update commands.

See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the module boundaries and [CONTRIBUTING.md](CONTRIBUTING.md) for development guidance.

## License

LNXForge is released under the MIT License. See [LICENSE](LICENSE).
