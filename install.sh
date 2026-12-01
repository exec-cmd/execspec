#!/bin/sh
set -eu

REPO="exec-cmd/execspec"
INSTALL_DIR="${XSPEC_INSTALL_DIR:-$HOME/.local/bin}"
VERSION="${XSPEC_VERSION:-latest}"

OS_RAW=$(uname -s)
ARCH_RAW=$(uname -m)

case "$OS_RAW" in
  Linux) os="linux" ;;
  Darwin) os="darwin" ;;
  *)
    echo "error: unsupported OS '$OS_RAW'" >&2
    exit 1
    ;;
esac

case "$ARCH_RAW" in
  x86_64 | amd64) arch="amd64" ;;
  aarch64 | arm64) arch="arm64" ;;
  *)
    echo "error: unsupported architecture '$ARCH_RAW'" >&2
    exit 1
    ;;
esac

ASSET="xspec-${os}-${arch}"
case "$ASSET" in
  xspec-linux-amd64 | xspec-linux-arm64 | xspec-darwin-arm64) ;;
  *)
    echo "error: no prebuilt binary for $os/$arch" >&2
    echo "Install from source with Go 1.27+:" >&2
    echo "  go install github.com/${REPO}/src/xspec@latest" >&2
    exit 1
    ;;
esac

if [ "$VERSION" = "latest" ]; then
  URL="https://github.com/${REPO}/releases/latest/download/${ASSET}"
else
  URL="https://github.com/${REPO}/releases/download/${VERSION}/${ASSET}"
fi

TMP_FILE=$(mktemp)
trap 'rm -f "$TMP_FILE"' EXIT INT TERM

echo "Downloading ${URL}..."
if command -v curl >/dev/null 2>&1; then
  curl -fsSL "$URL" -o "$TMP_FILE"
elif command -v wget >/dev/null 2>&1; then
  wget -qO "$TMP_FILE" "$URL"
else
  echo "error: curl or wget is required" >&2
  exit 1
fi

mkdir -p "$INSTALL_DIR"
DEST="${INSTALL_DIR}/xspec"
chmod +x "$TMP_FILE"
mv "$TMP_FILE" "$DEST"

echo "Installed xspec to ${DEST}"
case ":$PATH:" in
  *":$INSTALL_DIR:"*) ;;
  *)
    echo "Add ${INSTALL_DIR} to your PATH:"
    echo "  export PATH=\"${INSTALL_DIR}:\$PATH\""
    ;;
esac

if [ -r /dev/tty ]; then
  printf "Install the execspec agent skill globally now? [y/N] "
  if IFS= read -r ans </dev/tty; then
    case "$ans" in
      y | Y | yes | YES)
        "$DEST" install global --force </dev/tty
        exit 0
        ;;
    esac
  fi
  echo "You can install the skill later with: xspec install global"
else
  echo "Next: run 'xspec install global' to install the agent skill."
fi
