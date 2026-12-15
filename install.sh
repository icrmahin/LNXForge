#!/bin/sh
set -eu

REPOSITORY="icrmahin/LNXForge"
INSTALL_DIR="${LNXFORGE_INSTALL_DIR:-$HOME/.local/bin}"
VERSION="${LNXFORGE_VERSION:-latest}"
TMP_DIR="$(mktemp -d)"

cleanup() { rm -rf "$TMP_DIR"; }
trap cleanup EXIT HUP INT TERM

fail() {
  printf 'LNXForge installer: %s\n' "$1" >&2
  exit 1
}

fetch_to_file() {
  url="$1"; destination="$2"
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$url" -o "$destination"
  elif command -v wget >/dev/null 2>&1; then
    wget -q "$url" -O "$destination"
  else
    fail "curl or wget is required to download LNXForge."
  fi
}

# GitHub publishes a release before the release workflow finishes attaching its
# binary assets. Retry briefly to avoid failing during that upload window.
fetch_to_file_retry() {
  url="$1"; destination="$2"
  attempt=1
  max_attempts=30
  while [ "$attempt" -le "$max_attempts" ]; do
    if fetch_to_file "$url" "$destination" 2>/dev/null; then
      return 0
    fi
    if [ "$attempt" -lt "$max_attempts" ]; then
      printf '  Waiting for GitHub release assets (%s/%s)...\n' "$attempt" "$max_attempts"
      sleep 2
    fi
    attempt=$((attempt + 1))
  done
  return 1
}

fetch_text() {
  if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$1"
  elif command -v wget >/dev/null 2>&1; then
    wget -qO- "$1"
  else
    fail "curl or wget is required to download LNXForge."
  fi
}

[ "$(uname -s)" = "Linux" ] || fail "LNXForge currently supports Linux only."
case "$(uname -m)" in
  x86_64|amd64) ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) fail "Unsupported CPU architecture: $(uname -m). Supported: x86_64 and aarch64." ;;
esac

if [ "$VERSION" = "latest" ]; then
  RELEASE_JSON="https://api.github.com/repos/$REPOSITORY/releases/latest"
else
  case "$VERSION" in v*) TAG="$VERSION" ;; *) TAG="v$VERSION" ;; esac
  RELEASE_JSON="https://api.github.com/repos/$REPOSITORY/releases/tags/$TAG"
fi

RELEASE_DATA="$(fetch_text "$RELEASE_JSON")" || fail "Could not retrieve a LNXForge release. Check your connection and try again."
TAG="$(printf '%s\n' "$RELEASE_DATA" | sed -n 's/^[[:space:]]*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' | head -n 1)"
[ -n "$TAG" ] || fail "No published LNXForge release was found. The project may not have its first release yet."
RELEASE_VERSION="${TAG#v}"
ASSET="lnxforge_${RELEASE_VERSION}_linux_${ARCH}.tar.gz"
BASE_URL="https://github.com/$REPOSITORY/releases/download/$TAG"

printf '\n  LNXForge · Linux workstation manager\n'
printf '  Version: %s\n' "$TAG"
printf '  Architecture: linux/%s\n\n' "$ARCH"

fetch_to_file_retry "$BASE_URL/$ASSET" "$TMP_DIR/$ASSET" || fail "Could not download release asset after retries: $ASSET"
fetch_to_file_retry "$BASE_URL/checksums.txt" "$TMP_DIR/checksums.txt" || fail "Could not download release checksums after retries."

if command -v sha256sum >/dev/null 2>&1; then
  CHECKSUM_LINE="$(grep -F "  $ASSET" "$TMP_DIR/checksums.txt" | head -n 1 || true)"
  [ -n "$CHECKSUM_LINE" ] || fail "No checksum entry exists for $ASSET."
  (cd "$TMP_DIR" && printf '%s\n' "$CHECKSUM_LINE" | sha256sum --check --status -) || fail "Release checksum verification failed."
else
  fail "sha256sum is required to verify the downloaded release."
fi

tar -xzf "$TMP_DIR/$ASSET" -C "$TMP_DIR"
[ -f "$TMP_DIR/lnxforge" ] || fail "The release archive does not contain the lnxforge executable."

mkdir -p "$INSTALL_DIR"
if [ -e "$INSTALL_DIR/lnx" ] || [ -L "$INSTALL_DIR/lnx" ]; then
  if [ ! -L "$INSTALL_DIR/lnx" ] || [ "$(readlink "$INSTALL_DIR/lnx")" != "lnxforge" ]; then
    fail "Refusing to overwrite an existing path: $INSTALL_DIR/lnx"
  fi
fi
install -m 0755 "$TMP_DIR/lnxforge" "$INSTALL_DIR/lnxforge"
ln -sfn lnxforge "$INSTALL_DIR/lnx"
printf '  Installed: %s/lnxforge\n' "$INSTALL_DIR"
printf '  Alias:     %s/lnx\n' "$INSTALL_DIR"

case ":${PATH}:" in
  *":$INSTALL_DIR:"*) PATH_READY=1 ;;
  *) PATH_READY=0 ;;
esac

if [ "$PATH_READY" -eq 0 ] && [ "$INSTALL_DIR" = "$HOME/.local/bin" ]; then
  SHELL_NAME="$(basename "${SHELL:-sh}")"
  case "$SHELL_NAME" in
    bash) RC_FILE="$HOME/.bashrc" ;;
    zsh) RC_FILE="$HOME/.zshrc" ;;
    fish)
      FISH_DIR="$HOME/.config/fish"
      mkdir -p "$FISH_DIR"
      RC_FILE="$FISH_DIR/config.fish"
      if ! grep -Fq 'fish_add_path "$HOME/.local/bin"' "$RC_FILE" 2>/dev/null; then
        printf '\n# Added by LNXForge installer\nfish_add_path "$HOME/.local/bin"\n' >> "$RC_FILE"
      fi
      RC_FILE=""
      ;;
    *) RC_FILE="$HOME/.profile" ;;
  esac
  if [ -n "$RC_FILE" ] && ! grep -Fq '$HOME/.local/bin' "$RC_FILE" 2>/dev/null; then
    printf '\n# Added by LNXForge installer\nexport PATH="$HOME/.local/bin:$PATH"\n' >> "$RC_FILE"
  fi
fi

printf '\n  LNXForge is installed. Open a new terminal, then run:\n\n'
printf '    lnxforge\n'\nprintf '    lnx\n\n'
printf '  Other commands: lnx setup | system | doctor | update | uninstall\n\n'
