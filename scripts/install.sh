#!/bin/sh
# CTXbank 1-Click Installer for macOS & Linux
# Usage: curl -fsSL https://raw.githubusercontent.com/hamziCodes/CTXbank/main/scripts/install.sh | sh

set -e

REPO="hamziCodes/CTXbank"
INSTALL_DIR="/usr/local/bin"

echo "========================================"
echo "  CTXbank Fast Installer (macOS/Linux)"
echo "========================================"

# 1. Detect OS
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
case "$OS" in
  linux) OS="linux" ;;
  darwin) OS="darwin" ;;
  *) echo "Unsupported operating system: $OS" && exit 1 ;;
esac

# 2. Detect Architecture
ARCH="$(uname -m)"
case "$ARCH" in
  x86_64) ARCH="amd64" ;;
  arm64|aarch64) ARCH="arm64" ;;
  *) echo "Unsupported architecture: $ARCH" && exit 1 ;;
esac

echo "[1/4] Detected system: $OS / $ARCH"

# 3. Download the latest release (no API call, so no rate limit)
ASSET="ctx-${OS}-${ARCH}.tar.gz"
BASE="https://github.com/$REPO/releases/latest/download"
TEMP_DIR=$(mktemp -d)
trap 'rm -rf "$TEMP_DIR"' EXIT

echo "[2/4] Downloading $ASSET..."
curl -fsSL "$BASE/$ASSET" -o "$TEMP_DIR/$ASSET"
curl -fsSL "$BASE/checksums.txt" -o "$TEMP_DIR/checksums.txt"

# 4. Verify, then extract
echo "[3/4] Verifying SHA-256 checksum..."
EXPECTED=$(awk -v f="$ASSET" '$2 == f || $2 == "*" f { print $1 }' "$TEMP_DIR/checksums.txt")
if command -v sha256sum >/dev/null 2>&1; then
  ACTUAL=$(sha256sum "$TEMP_DIR/$ASSET" | awk '{ print $1 }')
else
  ACTUAL=$(shasum -a 256 "$TEMP_DIR/$ASSET" | awk '{ print $1 }')
fi
if [ -z "$EXPECTED" ] || [ "$EXPECTED" != "$ACTUAL" ]; then
  echo "Checksum verification failed for $ASSET. Nothing was installed." >&2
  exit 1
fi
tar -xzf "$TEMP_DIR/$ASSET" -C "$TEMP_DIR"

# Check write permissions for /usr/local/bin
if [ -w "$INSTALL_DIR" ]; then
  cp "$TEMP_DIR/ctx" "$INSTALL_DIR/ctx"
  chmod +x "$INSTALL_DIR/ctx"
else
  USER_BIN="$HOME/.ctxbank/bin"
  mkdir -p "$USER_BIN"
  cp "$TEMP_DIR/ctx" "$USER_BIN/ctx"
  chmod +x "$USER_BIN/ctx"
  INSTALL_DIR="$USER_BIN"

  # Add to PATH in rc files
  if [ -f "$HOME/.zshrc" ] && ! grep -q ".ctxbank/bin" "$HOME/.zshrc"; then
    echo 'export PATH="$HOME/.ctxbank/bin:$PATH"' >> "$HOME/.zshrc"
  fi
  if [ -f "$HOME/.bashrc" ] && ! grep -q ".ctxbank/bin" "$HOME/.bashrc"; then
    echo 'export PATH="$HOME/.ctxbank/bin:$PATH"' >> "$HOME/.bashrc"
  fi
fi

echo "[4/4] Binaries installed to $INSTALL_DIR"
echo ""
echo "+-------------------------------------------------------------+"
echo "|  CTXbank installed successfully!                            |"
echo "+-------------------------------------------------------------+"
echo ""
echo "Run 'ctx --help' in your terminal to get started."
