# Troubleshooting

## Installer says no release was found

The installer downloads published GitHub Release assets; it cannot install from an untagged source tree. Confirm that a release exists at https://github.com/icrmahin/LNXForge/releases. If no release is published, build from source using [Installation](INSTALLATION.md).

## `lnxforge: command not found`

Check whether the binary exists:

```sh
ls -l "$HOME/.local/bin/lnxforge" "$HOME/.local/bin/lnx"
printf '%s\n' "$PATH"
```

If the file exists, open a new terminal or add `$HOME/.local/bin` to your shell PATH. You can run it directly as `"$HOME/.local/bin/lnxforge"` while resolving PATH.

## Unsupported architecture or operating system

Prebuilt releases support Linux x86_64/AMD64 and AArch64/ARM64 only. Check with:

```sh
uname -s
uname -m
```

## Interactive UI does not start

Interactive mode needs a real terminal and `stty`. Run `lnxforge doctor` and ensure the command is launched from a terminal emulator or a TTY, not a non-interactive pipeline. CLI subcommands can be used without launching the TUI.

## Package manager is not detected

LNXForge supports APT, DNF, Pacman and Zypper. Check `lnxforge system` and `lnxforge doctor`. A derivative distribution may not expose a recognized package manager or expected `/etc/os-release` identifiers. Do not manually substitute package names from another distribution family.

## System package changes fail

System package operations may require `sudo` or `doas`, network access, working repositories and a healthy native package manager. Resolve package-manager errors independently, then rerun the LNXForge command. LNXForge intentionally requests confirmation before system-changing operations.

On Arch-family systems, install operations use a full system upgrade to avoid partial-upgrade behavior. Review the native package manager's proposed transaction before confirming.

## Flatpak application installation fails

Confirm Flatpak is installed and Flathub is configured:

```sh
flatpak --version
flatpak remotes --user
```

The catalog installs in user scope. Network access and a valid Flathub remote are required. The Visual Studio Code Flathub package is community repackaged, not supported by Microsoft.

## Theme does not change the whole desktop

The included theme packs target GTK applications. Automatic integration is limited to GNOME, Budgie, Cinnamon, MATE and XFCE. KDE Plasma shell, panels, icons and other desktop-specific appearance settings are not automatically configured.

Some applications need restarting after a GTK theme change. Yaru on Arch requires an AUR helper.

## Debloat scan returns no candidates or fails

A clean system may have no orphan packages. DNF orphan scanning may require `repoquery`. Flatpak entries are manual-review items, not automatic removal recommendations. Do not force-remove packages that are not listed as current candidates.

## Profile application stops partway through

Profile application performs a complete preflight, then executes steps sequentially. A later failure does not roll back already completed package or application installations. Resolve the reported failing step and rerun after reviewing the profile and current machine state.

An import will not overwrite an existing profile. Choose a new profile name or explicitly delete the old profile before importing again.

## Virtual machine setup fails

Confirm virtualization is enabled in UEFI/BIOS and that `/dev/kvm` exists. After LNXForge adds your account to `libvirt` or `kvm`, log out and back in. Check `lnx vm doctor` and verify the libvirt service is active.

## OpenCode Desktop does not appear in the application menu

LNXForge installs the AppImage and creates a per-user launcher under `~/.local/share/applications`. Check that `~/.local/opt/opencode-desktop/opencode-desktop.AppImage` exists, and refresh the desktop session or log out and back in. The AppImage is verified against the SHA-256 digest published in the official GitHub release metadata.

## Hardware tools are missing

Run `lnx hardware check` to see which commands are available. Install the supported diagnostic package bundle with `lnx hardware install-tools`. Sensor readings depend on kernel drivers and hardware support; an unavailable reading does not prove hardware failure.

## Security lab tools

Install with `lnx security install`. Only use network discovery or packet analysis on systems and networks you own or have explicit authorization to assess. Some Wireshark capture features require additional group or capability configuration by your distribution.

## Task catalogue does not show an item

Run `lnx tasks list` to see the task IDs and categories. `lnx tasks search <query>` searches names, IDs, categories and descriptions. A task can be visible while its native package mapping is unavailable on the current distribution; the preview shows unmapped package keys.

## Automation config refuses to skip confirmation

`skip_confirmation = true` only works for tasks marked automation-safe. OS updates, package cleanup, firewall changes, system-file edits, service enablement and virtualization configuration always require interactive review. Remove those entries from `auto_execute` or leave confirmation enabled.

## TUI says the terminal is too small

The TUI requires at least 80 columns by 24 rows. Resize the terminal, or use `--size-bypass` / `-s` to override the size check. The override does not change the actual terminal dimensions.
## Flutter or Android SDK installation fails

Check connectivity, available disk space and write access to your home directory. Flutter's archive checksum is verified against Google's release manifest. Android SDK package installation uses Google's command-line tools.

Run:

```sh
lnxforge sdk doctor
```

If Android licenses are required, use the SDK's `sdkmanager --licenses` command from the installed command-line tools. Do not bypass checksum verification.

## Android emulator fails to start or is slow

Linux hardware acceleration requires KVM. Check that `/dev/kvm` exists and that your user has permission to access it. Enable virtualization in firmware if it is disabled. Without KVM, emulator performance can be poor and some images may not start.

## Collect useful diagnostics

When reporting an issue, include:

```sh
lnx version
lnx system
lnx doctor
```

Also include the exact command, full error output, distribution/version, architecture and desktop environment. Remove usernames, hostnames, paths or other private information before posting logs publicly.
