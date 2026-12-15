# Contributing

Thanks for helping improve LNXForge.

## Development requirements

- Go 1.26 or newer.
- Linux for interactive TUI testing.
- A disposable VM is recommended for package-manager integration tests.

## Local checks

```sh
gofmt -w $(find . -name '*.go' -type f)
go vet ./...
go test ./...
go build ./cmd/lnxforge
```

## Contribution rules

- Keep distribution-specific package names in `internal/pkgmgr`.
- Do not assume GNOME or a specific shell.
- Do not run package changes in unit tests. Use fake commands or plan-level tests.
- Every system-changing action must have an explicit preview and confirmation.
- Never add automatic software removal without dependency analysis, exclusions and a dry-run review.
- Add tests for distro detection, package mappings and command construction.
- Prefer standard-library dependencies unless a new dependency materially improves reliability or maintainability.

Please include the distribution, desktop environment, shell, command and relevant diagnostics when reporting a bug.
