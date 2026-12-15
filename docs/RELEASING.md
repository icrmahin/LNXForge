# Release process

## Release model

LNXForge distributes standalone Linux binaries through GitHub Releases. Users install or upgrade with the repository's `install.sh`. The release workflow is triggered by pushing a version tag matching `v*`.

## Before tagging

1. Update user-facing documentation for every behavior or command change.
2. Update the version/changelog notes as appropriate.
3. Run `make check` and inspect the changes.
4. Confirm CI passes on the exact commit intended for release.
5. Verify that the installer asset names still match the workflow output.

## Publish

Create and push a semantic version tag from the intended commit:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The GitHub Actions release workflow:

- checks out the tagged source;
- sets up the Go version declared in `go.mod`;
- runs `go test ./...`;
- builds Linux AMD64 and ARM64 binaries with CGO disabled;
- packages each binary as a tar.gz archive;
- generates SHA-256 checksums;
- creates a GitHub Release with generated release notes and all archives/checksums.

Expected assets:

- `lnxforge_<version>_linux_amd64.tar.gz`
- `lnxforge_<version>_linux_arm64.tar.gz`
- `checksums.txt`

The installer selects the archive based on `uname -m`, downloads the matching archive and checksum file, and verifies the archive before installing.

## Verify a release

After the workflow completes:

1. Open https://github.com/icrmahin/LNXForge/releases.
2. Confirm the release is published and not a draft or prerelease.
3. Confirm both architecture archives and `checksums.txt` exist.
4. Check that archive names and checksum entries match exactly.
5. Test the installer on a clean Linux environment for each supported architecture before announcing broad compatibility.

CI tests and cross-compilation do not prove successful installation on every supported distribution. Record actual distro/architecture test coverage separately.

## Version and compatibility

Use tags in `vMAJOR.MINOR.PATCH` form. Do not move or overwrite a published version tag. Publish a new patch/minor/major tag for fixes and features.

The CLI command `lnxforge update` is reserved for native operating-system package updates. Re-running the installer upgrades the LNXForge binary. If a future in-app self-updater is added, give it a distinct command so the two update meanings remain unambiguous.

## Rollback

To roll back, reinstall a previously published version:

```sh
LNXFORGE_VERSION=0.1.0 sh -c 'curl -fsSL https://raw.githubusercontent.com/icrmahin/LNXForge/main/install.sh | sh'
```

The installer replaces only the executable. User profiles and SDK directories remain separate from the binary.
