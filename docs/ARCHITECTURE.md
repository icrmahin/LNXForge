# LNXForge architecture

LNXForge is a persistent Linux workstation manager. The CLI and TUI are entry points; operating-system-specific behavior lives behind native package-manager, desktop and SDK modules.

## Current structure

```text
cmd/lnxforge/          CLI entry point
internal/app/          CLI command routing and output
internal/system/       Distribution, desktop, shell and host detection
internal/pkgmgr/       APT, DNF, Pacman and Zypper adapters; stack mappings
internal/workstation/  Whole-profile preflight and sequential application
internal/apps/         Flathub catalog, user-scope install and removal
internal/themes/       Optional GTK theme catalog and desktop adapters
internal/debloat/      Read-only cleanup inventory and selected removal
internal/profile/      Versioned, portable JSON profile storage
internal/sdk/          Flutter and Google Android CLI / SDK automation
internal/toolbox/      Virtualization, authorized security, hardware and developer tool installers
internal/tasks/        Typed five-category task catalogue, plans, search and execution
internal/config/       Strict top-level TOML automation settings
internal/tui/          Keyboard-driven workstation control center
install.sh             Release binary bootstrap installer
.github/workflows/     CI and tagged cross-architecture releases
```

## Module boundaries

- **System detection:** parse `/etc/os-release`, host architecture, kernel, desktop session and login shell. Desktop detection never decides which package manager to use.
- **Package manager:** translate logical stack keys to native package names. Build and command construction are tested independently of execution. Arch installs include a full system upgrade to avoid partial upgrades.
- **Workstation profiles:** validate stacks, app IDs, themes, shell preference and SDK architecture before making changes. Apply runs sequentially; it is not an OS-level transaction and cannot automatically roll back completed steps.
- **Application catalog:** install Flatpak apps per-user through Flathub. Catalog entries are explicit application IDs rather than arbitrary remote package names.
- **Themes:** Yaru uses native package mappings; WhiteSur and Fluent use upstream source archives pinned to commit IDs. The module styles GTK applications on supported desktop environments; it does not replace a shell, panel or dock.
- **Debloat:** scan native orphan/unneeded packages and list installed Flatpaks for manual review. Simulate native package removal before confirmation, rescan selected candidates immediately before removal, and retain Flatpak app data by default.
- **SDK manager:** download Flutter stable using its published SHA-256, install Google's Android CLI per-user, manage a dedicated Android SDK directory, and update Bash/Zsh/Fish environment files using a managed block.
- **Workstation toolbox:** translate VM, security-lab, hardware and terminal bundles into native packages. Third-party developer installers are downloaded over HTTPS from allow-listed official origins. OpenCode Desktop is installed as a per-user AppImage after SHA-256 verification against the official GitHub release metadata.
- **Task catalogue:** use typed task records grouped into five categories. A task may refer to a package key, developer stack, Flathub ID or a named Go action; the catalogue never evaluates arbitrary shell text. Plan generation rejects incompatible multi-select combinations and reports unsupported package mappings.
- **Automation config:** parse a small, strict TOML subset. `auto_execute` resolves only known task names/IDs. Confirmation bypass is guarded by a task-level automation-safe allowlist.

## Native package adapters

- APT: Debian-family distributions.
- DNF: Fedora and RHEL-family distributions.
- Pacman: Arch-family distributions. Install operations use a full system upgrade.
- Zypper: openSUSE/SUSE distributions.
- APK: Alpine Linux.
- XBPS: Void Linux.
- eopkg: Solus.

Desktop and shell detection are independent of these adapters. LNXForge's TUI works in desktop and headless terminal sessions. Theme application is narrower: GNOME, Budgie, Cinnamon, MATE and XFCE have automatic GTK integration. KDE Plasma and other desktops are not modified automatically.

## Safety invariants

1. Show a plan before system-changing actions.
2. Require explicit confirmation for installation, update and removal.
3. Never guess package names across distribution families.
4. Never automatically remove a desktop environment or bulk-purge software.
5. Revalidate cleanup candidates before removal to avoid stale selections.
6. Validate profile contents before applying any component.
7. Keep SDKs and profile files in the user's home directory.
8. Keep shell configuration changes inside an idempotent LNXForge-managed block.

## Known limitations

- Orphan detection depends on package-manager query support; DNF may require `repoquery`.
- GTK theme packs do not configure KDE Plasma's native theme, icons or shell.
- Hardware inventory is diagnostic only; it does not run destructive disk tests or flash firmware. Security tooling is for authorized targets only.
- Shell preferences are stored in profiles, but login-shell switching is not automated.
- Profile application is sequential and cannot roll back completed installations.
- User-level runtime managers such as pnpm and Bun, wallpaper catalogs and desktop-specific shell packs remain future modules.
