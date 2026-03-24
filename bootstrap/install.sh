#!/bin/sh
# Portunix Starter bootstrap script
# Usage: curl -fsSL https://get.portunix.dev/install | bash
set -e

VERSION="${PTX_STARTER_VERSION:-latest}"
INSTALL_DIR="${PTX_STARTER_DIR:-$HOME/.portunix/bin}"
BASE_URL="https://get.portunix.dev/releases"

# Detect OS
OS="$(uname -s)"
case "$OS" in
    Linux)  OS="linux" ;;
    Darwin) OS="darwin" ;;
    *)      echo "Error: unsupported OS: $OS"; exit 1 ;;
esac

# Detect architecture
ARCH="$(uname -m)"
case "$ARCH" in
    x86_64)  ARCH="amd64" ;;
    aarch64) ARCH="arm64" ;;
    arm64)   ARCH="arm64" ;;
    *)       echo "Error: unsupported architecture: $ARCH"; exit 1 ;;
esac

BINARY="ptx-starter-${OS}-${ARCH}"
URL="${BASE_URL}/${VERSION}/${BINARY}"
CHECKSUM_URL="${URL}.sha256"

echo "Portunix Starter installer"
echo "Platform: ${OS} ${ARCH}"
echo ""

# Create install directory
mkdir -p "$INSTALL_DIR"

# Download binary
echo "Downloading ptx-starter..."
if command -v curl >/dev/null 2>&1; then
    curl -fsSL "$URL" -o "${INSTALL_DIR}/ptx-starter"
    curl -fsSL "$CHECKSUM_URL" -o "/tmp/ptx-starter.sha256"
elif command -v wget >/dev/null 2>&1; then
    wget -q "$URL" -O "${INSTALL_DIR}/ptx-starter"
    wget -q "$CHECKSUM_URL" -O "/tmp/ptx-starter.sha256"
else
    echo "Error: curl or wget is required"
    exit 1
fi

# Verify checksum
echo "Verifying checksum..."
EXPECTED=$(cat /tmp/ptx-starter.sha256 | awk '{print $1}')
ACTUAL=$(sha256sum "${INSTALL_DIR}/ptx-starter" | awk '{print $1}')
rm -f /tmp/ptx-starter.sha256

if [ "$EXPECTED" != "$ACTUAL" ]; then
    echo "Error: checksum mismatch"
    rm -f "${INSTALL_DIR}/ptx-starter"
    exit 1
fi

chmod +x "${INSTALL_DIR}/ptx-starter"

echo "ptx-starter installed to ${INSTALL_DIR}/ptx-starter"
echo ""
echo "Running ptx-starter init..."
echo ""

# Run starter
"${INSTALL_DIR}/ptx-starter" init "$@"
