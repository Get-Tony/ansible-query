#!/usr/bin/env bash
# Build ansible-query static binary.
# Usage: ./scripts/build.sh [--version VERSION]
# Env: VERSION (default v1.0.0), ENABLE_UPX=1 to compress with upx
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

BINARY="ansible-query"
VERSION="${VERSION:-v1.0.0}"
BUILD_DIR="${BUILD_DIR:-build}"
BIN_DIR="$BUILD_DIR/bin"

usage() {
  echo "Usage: $0 [--version VERSION]"
  echo "  --version  Set version (default: v1.0.0 or \$VERSION)"
  echo "  Env: ENABLE_UPX=1 to compress with upx"
  exit 0
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -h|--help) usage ;;
    --version) [[ $# -lt 2 ]] && { echo "Missing argument for --version" >&2; exit 1; }; VERSION="$2"; shift 2 ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
  esac
done

mkdir -p "$BIN_DIR"
LDFLAGS="-s -w -extldflags=-static -X main.Version=$VERSION"
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="$LDFLAGS" -o "$BIN_DIR/$BINARY" .

if [[ "${ENABLE_UPX:-}" = "1" ]] && command -v upx >/dev/null 2>&1; then
  upx -9 "$BIN_DIR/$BINARY"
fi

echo "Built $BIN_DIR/$BINARY (version $VERSION)"
