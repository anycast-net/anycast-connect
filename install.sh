#!/bin/sh
#
# Anycast Connect installer
# Usage: curl -fsSL https://anycast.com/install | sh
#
set -e

REPO="anycast-net/any"
BINARY="any"
INSTALL_DIR="/usr/local/bin"

# Detect OS
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"

case "$ARCH" in
  x86_64)  ARCH="amd64" ;;
  aarch64|arm64) ARCH="arm64" ;;
  *) echo "Unsupported architecture: $ARCH"; exit 1 ;;
esac

case "$OS" in
  linux|darwin) ;;
  *) echo "Unsupported OS: $OS"; exit 1 ;;
esac

ASSET="${BINARY}-${OS}-${ARCH}"
echo "Downloading ${ASSET}..."

# Get latest release URL
LATEST=$(curl -fsSL "https://api.github.com/repos/${REPO}/releases/latest" | grep "browser_download_url.*${ASSET}" | head -1 | cut -d '"' -f 4)

if [ -z "$LATEST" ]; then
  echo "Could not find release for ${ASSET}"
  echo "Check https://github.com/${REPO}/releases"
  exit 1
fi

# Download
TMPFILE=$(mktemp)
curl -fsSL "$LATEST" -o "$TMPFILE"
chmod +x "$TMPFILE"

# Install
if [ -w "$INSTALL_DIR" ]; then
  mv "$TMPFILE" "${INSTALL_DIR}/${BINARY}"
  echo "Installed to ${INSTALL_DIR}/${BINARY}"
else
  # Try with sudo, fall back to ~/bin
  if command -v sudo >/dev/null 2>&1; then
    sudo mv "$TMPFILE" "${INSTALL_DIR}/${BINARY}"
    echo "Installed to ${INSTALL_DIR}/${BINARY}"
  else
    mkdir -p "$HOME/bin"
    mv "$TMPFILE" "$HOME/bin/${BINARY}"
    echo "Installed to $HOME/bin/${BINARY}"
    echo "Add ~/bin to your PATH if not already there"
  fi
fi

echo ""
echo "Run: any up --token <your-token> --expose localhost:5432"
