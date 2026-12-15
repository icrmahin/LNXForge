# User guide

## First launch

Run either command:

```sh
lnx
# or
lnxforge
```

The interactive terminal control center is keyboard-driven. Use the arrow keys to move, Enter to open or confirm, Space to toggle selections, and `q` to go back or quit where shown. A real interactive terminal and `stty` are required.

For guided developer setup, run `lnx setup` (or `lnxforge setup`). `lnx` is installed as an alias to the same executable.

## Inspect your machine

```sh
lnxforge system
lnxforge doctor
```

System information reports the detected distribution, version, architecture, kernel, desktop session, shell and package manager. Diagnostics check the supported package manager, terminal controls and privilege-escalation tools; Flatpak and desktop settings utilities are optional.

LNXForge detects the distribution/package manager independently from the desktop environment and shell.

## Developer stacks

Choose one or more stacks in the TUI. The CLI stack catalog currently includes:

| Stack | Typical contents |
| --- | --- |
| `essentials` | Git, curl, wget, certificates, archive tools and native build tools |
| `javascript` | Node.js and npm |
| `nextjs` | Node.js and npm prerequisites for React/Next.js work |
| `expo` | Node.js, OpenJDK and Android platform tools |
| `python` | Python 3, pip and virtual-environment support |
| `rust` | Rust compiler and Cargo |
| `go` | Go toolchain |
| `flutter` | Native prerequisites, OpenJDK and Android platform tools |
| `containers` | Podman, jq, ripgrep and fzf |

Package names are mapped to the detected native package manager. LNXForge resolves and deduplicates the package plan before execution and asks for confirmation. Some package mappings can be unavailable on a particular distribution.

The stack catalog installs distribution packages. It does not currently install pnpm, Bun or other user-level JavaScript runtime managers.

## Applications

The application catalog uses Flathub and installs applications in the current user's Flatpak scope.

```sh
lnxforge apps list
lnxforge apps installed
lnxforge apps install org.mozilla.firefox dev.zed.Zed
lnxforge apps remove org.mozilla.firefox
```

Use IDs shown by `apps list`; arbitrary IDs outside the catalog are not accepted. Flatpak must be installed and available. The Flathub Visual Studio Code package is a community repackaging, not a Microsoft-supported distribution. Removing an app retains its Flatpak data by default.

Install the entire catalog (review the list first; this can consume substantial disk space):

```sh
lnx apps install-all
# equivalent alias:
lnx software install-all
```

In the TUI application catalog, press `l` to select every entry, then `s` to review the install plan.

## Unified task catalogue

The TUI includes five searchable task categories:

| Category | Included areas |
| --- | --- |
| Applications Setup | Developer stacks and the Flathub software catalogue |
| Gaming | Steam, Heroic, Lutris, Bottles, Proton tools, emulators, Wine/GameMode/MangoHud and Vulkan tools |
| Security | Authorized network assessment tools, Lynis, rkhunter and UFW/Firewalld inspection/configuration |
| System Setup | OS updates, cache cleanup, virtualization, multimedia codecs, PipeWire, Timeshift, SSD TRIM and zRAM |
| Utilities | Printer/CUPS, Bluetooth, Wi-Fi, monitors, service inventory and SSH configuration inspection |

Use `[` and `]` to change category, `/` to search, Space or Enter to select, `l` to select all compatible multi-select tasks in the current view, and `s` to review the selected plan. The review screen shows task descriptions, impact flags, native package commands and Flatpak application IDs. Press `y` only after reviewing the plan.

CLI equivalents:

```sh
lnx tasks list
lnx tasks list Gaming
lnx tasks search firewall
lnx tasks preview app:com.valvesoftware.Steam gaming:runtime
lnx tasks run app:com.valvesoftware.Steam gaming:runtime
```

Task IDs are shown by `lnx tasks list`; use IDs rather than display names for CLI execution. Multi-select is limited to tasks explicitly marked as compatible. Single-select tasks such as OS updates, firewall baselines, virtualization setup and service/configuration changes cannot be combined with unrelated tasks.

### TOML automation

Create a TOML file with named tasks:

```toml
auto_execute = [
  "Firefox",
  "Steam",
  "Gaming runtime dependencies"
]
skip_confirmation = false
size_bypass = false
```

Run it with:

```sh
lnx --config ~/.config/lnxforge/automation.toml
```

`auto_execute` accepts task display names or task IDs. Unknown entries are reported and skipped. `skip_confirmation = true` is accepted only when every selected task is explicitly marked automation-safe; system updates, package cleanup, firewall changes, system-file edits, service changes and virtualization configuration remain confirmation-gated. `size_bypass = true` skips the TUI's 80x24 minimum-size check. Global aliases are `-c`, `-y` and `-s`.

The parser supports the documented top-level keys only and rejects unknown keys, duplicate keys and malformed arrays/booleans. It is intentionally not a complete TOML implementation.
## GTK themes

```sh
lnxforge themes list
lnxforge themes install yaru
lnxforge themes install whitesur
lnxforge themes install fluent
lnxforge themes apply yaru
```

Theme IDs:

- `yaru` — Ubuntu-inspired.
- `whitesur` — macOS-inspired.
- `fluent` — Windows-inspired.

These packs customize GTK applications, not the complete desktop shell, panel, dock, or icon system. Automatic GTK integration is supported on GNOME, Budgie, Cinnamon, MATE and XFCE. KDE Plasma and other environments can use LNXForge, but are not automatically reconfigured by these theme adapters.

WhiteSur and Fluent archives are pinned to upstream commits. Yaru uses native package mappings; Arch requires an AUR helper. Theme installation can download upstream source and run its installer as the current user; inspect the upstream project if you need to audit its behavior.

## Software cleanup

Start with a read-only scan:

```sh
lnxforge debloat scan
```

System candidates are packages reported by the native package manager as orphaned or unneeded. Installed Flatpak applications are shown for manual review; they are not automatically labelled as bloat.

Remove only explicitly reviewed candidates:

```sh
lnxforge debloat remove --system=package-one,package-two
lnxforge debloat remove --flatpak=org.example.Application
```

The tool rescans candidates before removal and simulates native package removal before asking for confirmation. Review the package manager's transaction output. Flatpak app data is retained by default. No blanket purge or automatic desktop-environment removal is performed.

Orphan detection depends on native tooling; DNF systems may need `repoquery`.

## Workstation profiles

Profiles are versioned JSON manifests stored under `$XDG_CONFIG_HOME/lnxforge/profiles` (normally `~/.config/lnxforge/profiles`).

Save a profile:

```sh
lnxforge profile save frontend \
  --stacks=essentials,javascript,nextjs \
  --apps=org.mozilla.firefox,dev.zed.Zed \
  --theme=yaru \
  --shell=zsh \
  --flutter
```

Available operations:

```sh
lnxforge profile list
lnxforge profile show frontend
lnxforge profile export frontend ./frontend.json
lnxforge profile import ./frontend.json
lnxforge profile apply frontend
lnxforge profile delete frontend
```

Supported save options are `--stacks=`, `--apps=`, `--theme=`, `--shell=`, `--flutter` and `--android`. The interactive profile-save flow can also capture current selections and detected installed SDKs.

Import validates the manifest and refuses to overwrite an existing profile. Applying a profile validates the whole manifest and previews the plan first. Actions then run sequentially: if a later action fails, completed earlier installations are not rolled back. A shell value is stored as a preference only; LNXForge does not change the login shell.

Treat imported profile files as configuration that can trigger package and application installation when applied. Review the plan before confirming.

## Flutter and Android

```sh
lnxforge sdk doctor
lnxforge sdk flutter install
lnxforge sdk android install
lnxforge sdk android update
lnxforge sdk emulator create medium_phone
lnxforge sdk emulator list
lnxforge sdk emulator start medium_phone
```

Flutter stable is downloaded using Google's official release manifest and its published SHA-256 checksum, then installed under `~/.local/share/lnxforge/flutter`.

Google's Android command-line tools and SDK are installed per-user. The SDK defaults to `~/Android/Sdk` and includes platform tools, emulator, Android API 36, build tools 36.0.0, command-line tools and a Google APIs system image. Android command-line configuration is written to `~/.androidrc` with restrictive permissions, selecting the managed SDK and disabling usage metrics.

Bash, Zsh and Fish startup files receive an idempotent LNXForge-managed environment block. Flutter is configured to use the Android SDK when both are installed.

Linux emulator acceleration requires KVM. Check that hardware virtualization is enabled and that your user can access `/dev/kvm`; without KVM, performance can be poor or startup can fail. Emulator images and SDK downloads require network access and disk space.

## Workstation toolbox

### Virtual machines

```sh
lnx vm doctor
lnx vm setup
```

Installs QEMU/KVM, libvirt, Virtual Machine Manager and UEFI firmware using the detected native package manager. The setup enables the available libvirt service and may add your account to the `libvirt` and `kvm` groups. Log out and back in after group changes. Hardware virtualization must be enabled in firmware; `/dev/kvm` must be available for acceleration.

### Authorized security lab

```sh
lnx security list
lnx security doctor
lnx security install
```

Installs Nmap, Wireshark, tcpdump, traceroute, whois, DNS utilities and netcat. These are network discovery and packet-analysis tools. Use them only on systems and networks you own or have explicit permission to assess.

### Hardware diagnostics

```sh
lnx hardware check
lnx hardware install-tools
```

The report checks CPU, memory, block storage, PCI and USB inventory. Optional tools include `inxi`, `sensors`, `smartctl`, `nvme`, `fwupdmgr`, Vulkan diagnostics and `nvidia-smi`. Installation adds inspection utilities; it does not flash firmware, change storage or run destructive disk tests.

### Desktop customization

```sh
lnx desktop status
lnx desktop themes list
lnx desktop themes install whitesur
lnx desktop install-tools
```

Theme packs customize GTK applications. GNOME Tweaks and Extension Manager are available only when GNOME is detected. This does not automatically replace KDE Plasma, panels, docks, icon themes or wallpapers.

### Developer utilities

```sh
lnx devtools list
lnx devtools install opencode
lnx devtools install opencode-desktop
lnx devtools install hex
lnx devtools install pnpm
lnx devtools install bun
lnx devtools install helix
lnx devtools install-all
```

OpenCode CLI and OpenCode Desktop use the official OpenCode release channels. Desktop is installed as a per-user AppImage under `~/.local/opt/opencode-desktop`; its SHA-256 digest is checked against GitHub release metadata before installation. Hex uses Anoma's official Linux installer. pnpm and Bun use their official installer scripts. Helix and GitHub CLI use distribution packages. The complete bundle also installs Zsh, autosuggestions, syntax highlighting, Fastfetch where mapped, fzf, ripgrep, fd, bat, jq and Rust Analyzer.

The full developer bundle installs several tools sequentially. If one installer fails, the command stops and reports which tool failed; tools installed earlier remain installed.

## Operating-system updates

```sh
lnxforge update
```

This previews and confirms the native system package upgrade command for the detected package manager. It updates the operating system, not the LNXForge executable. Review the package manager's transaction carefully.

## Remove LNXForge

To remove only the LNXForge command-line program and its `lnx` alias:

```sh
lnx uninstall
# or
lnx delete
```

The command asks before deleting. Use `--yes` to skip the confirmation. Saved profiles, Flutter and Android SDKs, Flatpak applications, theme assets and system packages are left in place.

## Supported platforms and boundaries

Package-manager adapters: APT (Debian/Ubuntu family), DNF (Fedora/RHEL family), Pacman (Arch family), Zypper (openSUSE/SUSE family), APK (Alpine), XBPS (Void) and eopkg (Solus). Individual package mappings are capability-specific; an unmapped task is reported instead of borrowing a package name from another distribution.

The TUI is terminal-based and can run in many desktop environments or headless sessions. Desktop-specific theme support is narrower than general CLI/TUI support. Release binaries target Linux x86_64 and AArch64. Other architectures and non-Linux systems are not currently supported.
