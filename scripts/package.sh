#!/usr/bin/env bash
# Package ansible-query as tar.gz for distribution.
# Usage: ./scripts/package.sh [--version v1.0.0]
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

BINARY="ansible-query"
VERSION="${VERSION:-v1.0.0}"
BUILD_DIR="${BUILD_DIR:-build}"
DIST_DIR="$BUILD_DIR/dist"

usage() {
  echo "Usage: $0 [--version VERSION]"
  echo "  --version  Version tag (default: v1.0.0, or \$VERSION)"
  echo "Environment: VERSION, BUILD_DIR"
  exit 0
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -h|--help) usage ;;
    --version) VERSION="$2"; shift 2 ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
  esac
done

BIN_PATH="$BUILD_DIR/bin/$BINARY"
if [[ ! -f "$BIN_PATH" ]]; then
  echo "Binary not found at $BIN_PATH. Run ./scripts/build.sh first." >&2
  exit 1
fi

mkdir -p "$DIST_DIR"

# Tar.gz
TAR_NAME="${BINARY}_${VERSION#v}_linux_amd64.tar.gz"
TAR_PATH="$DIST_DIR/$TAR_NAME"
echo "Creating $TAR_PATH ..."
tar -czf "$TAR_PATH" -C "$BUILD_DIR/bin" "$BINARY"
(cd "$DIST_DIR" && sha256sum "$TAR_NAME" > "$TAR_NAME.sha256")

echo
echo "Packages in $DIST_DIR/:"
ls -la "$DIST_DIR/"
