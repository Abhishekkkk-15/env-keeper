#!/bin/sh
set -e

# Repository settings
REPO="Abhishekkkk-15/env-keeper"

# Detect OS and Architecture
OS="$(uname -s | tr '[:upper:]' '[:lower:]')"
ARCH="$(uname -m)"

case "$OS" in
  darwin)
    PLATFORM="darwin"
    ;;
  linux)
    PLATFORM="linux"
    ;;
  *)
    echo "Unsupported OS: $OS"
    exit 1
    ;;
esac

case "$ARCH" in
  x86_64 | amd64)
    ARCH_NAME="amd64"
    ;;
  arm64 | aarch64)
    ARCH_NAME="arm64"
    ;;
  *)
    echo "Unsupported Architecture: $ARCH"
    exit 1
    ;;
esac

echo "Detecting latest release of env-keeper..."
# Fetch the latest release version from GitHub API
LATEST_RELEASE_JSON=$(curl -s "https://api.github.com/repos/$REPO/releases/latest")
VERSION=$(echo "$LATEST_RELEASE_JSON" | grep '"tag_name":' | sed -E 's/.*"([^"]+)".*/\1/')

if [ -z "$VERSION" ]; then
  echo "Error: Could not retrieve latest version tag. Fallback to repository fetch."
  exit 1
fi

echo "Latest version found: $VERSION"

BINARY_NAME="env-keeper-${VERSION}-${PLATFORM}-${ARCH_NAME}"
DOWNLOAD_URL="https://github.com/$REPO/releases/download/${VERSION}/${BINARY_NAME}"

# Define installation path
INSTALL_DIR="/usr/local/bin"
TARGET_PATH="$INSTALL_DIR/env-keeper"

# Temporary directory for downloading
TMP_DIR=$(mktemp -d)
TMP_BINARY="$TMP_DIR/env-keeper"

echo "Downloading $DOWNLOAD_URL..."
if ! curl -sL -o "$TMP_BINARY" "$DOWNLOAD_URL"; then
  echo "Error: Failed to download binary."
  rm -rf "$TMP_DIR"
  exit 1
fi

chmod +x "$TMP_BINARY"

echo "Installing to $TARGET_PATH..."
if [ -w "$INSTALL_DIR" ]; then
  mv "$TMP_BINARY" "$TARGET_PATH"
else
  echo "Root permissions required to install to $INSTALL_DIR. Prompting for sudo..."
  if ! sudo mv "$TMP_BINARY" "$TARGET_PATH"; then
    echo "Error: Failed to move binary to $INSTALL_DIR"
    rm -rf "$TMP_DIR"
    exit 1
  fi
fi

# Clean up
rm -rf "$TMP_DIR"

echo "env-keeper successfully installed!"
env-keeper --help
