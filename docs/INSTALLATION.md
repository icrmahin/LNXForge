# Installation

## Requirements

- Linux on x86_64 (AMD64) or AArch64 (ARM64).
- A POSIX-compatible shell.
- `curl` or `wget` to download the installer and release assets.
- `sha256sum` to verify the downloaded release archive.
- A published LNXForge GitHub Release.

The standalone binary does not require Go, Git, or a desktop environment. Interactive mode requires a real terminal and `stty`. System package operations may require `sudo` or `doas`.

## One-command installation

Install the latest stable release for the current CPU architecture:

```sh
curl -fsSL https://raw.githubusercontent.com/icrmahin/LNXForge/main/install.sh | sh
```

The installer downloads the matching release archive and checksum file from GitHub Releases, verifies SHA-256, extracts the executable, and installs it to `~/.local/bin/lnxforge`. It does not use root privileges.

Open a new terminal if necessary, then run:

```sh
lnxforge
```

If `~/.local/bin` is not already on PATH, the installer adds it to the detected shell's startup configuration (Bash, Zsh, Fish, or the POSIX profile fallback). Start a new shell session for the change to take effect.

## Install a specific version

```sh
LNXFORGE_VERSION=0.1.0 curl -fsSL https://raw.githubusercontent.com/icrmahin/LNXForge/main/install.sh | sh
```

The installer also accepts a version with a leading `v`, such as `v0.1.0`.

## Choose another install directory

```sh
LNXFORGE_INSTALL_DIR="$HOME/bin" curl -fsSL https://raw.githubusercontent.com/icrmahin/LNXForge/main/install.sh | sh
```

Ensure the chosen directory is on your PATH.

## Verify installation

```sh
command -v lnxforge
lnxforge version
lnxforge doctor
```

## Build from source

Use this path when a release is not yet published or when developing LNXForge.

Requirements: Go 1.26+ and Make.

```sh
git clone https://github.com/icrmahin/LNXForge.git
cd LNXForge
make check
make build
install -Dm755 dist/lnxforge "$HOME/.local/bin/lnxforge"
```

The binary built by Make uses the development version label unless `VERSION` is supplied:

```sh
make build VERSION=v0.1.0
```

## Upgrade

Re-run the installer to replace the current binary with the latest release:

```sh
curl -fsSL https://raw.githubusercontent.com/icrmahin/LNXForge/main/install.sh | sh
```

To install a pinned version, set `LNXFORGE_VERSION` as shown above. The installer replaces only the LNXForge executable; it does not modify profiles, SDK installations, application data, or system packages.

The command `lnxforge update` is different: it updates the Linux operating system using its native package manager. It does not update LNXForge itself.

## Uninstall

```sh
rm -f "$HOME/.local/bin/lnxforge"
```

Optionally remove the installer-managed PATH line from your shell startup file if you no longer use `~/.local/bin` for other tools.

LNXForge does not automatically delete user profiles, Flutter, Android SDK files, Flatpak applications, or theme files during binary removal. Review and remove those separately if desired.

## Release availability

The installer requires a published GitHub Release containing:

- `lnxforge_<version>_linux_amd64.tar.gz`
- `lnxforge_<version>_linux_arm64.tar.gz`
- `checksums.txt`

If no release exists, the installer exits with a clear error. See [Release process](RELEASING.md).
