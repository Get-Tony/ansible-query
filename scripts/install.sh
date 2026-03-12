#!/usr/bin/env bash
# Install ansible-query from build output to PREFIX.
# Usage: ./scripts/install.sh [--prefix /usr/local]
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

BINARY="ansible-query"
PREFIX="${PREFIX:-${HOME:-/usr/local}/.local}"
BUILD_DIR="${BUILD_DIR:-build}"
BIN_PATH="$BUILD_DIR/bin/$BINARY"

usage() {
  echo "Usage: $0 [--prefix PREFIX]"
  echo "  --prefix  Install prefix (default: \$HOME/.local)"
  echo "Environment: PREFIX, BUILD_DIR"
  exit 0
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -h|--help) usage ;;
    --prefix) PREFIX="$2"; shift 2 ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
  esac
done

if [[ ! -f "$BIN_PATH" ]]; then
  echo "Binary not found at $BIN_PATH. Run ./scripts/build.sh first." >&2
  exit 1
fi

BINDIR="$PREFIX/bin"
MANDIR="$PREFIX/share/man/man1"
COMPDIR="$PREFIX/share/bash-completion/completions"

echo "Installing to $PREFIX ..."
mkdir -p "$BINDIR"
install -m 755 "$BIN_PATH" "$BINDIR/$BINARY"

if [[ -f "docs/man1/$BINARY.1" ]]; then
  mkdir -p "$MANDIR"
  install -m 644 "docs/man1/$BINARY.1" "$MANDIR/$BINARY.1"
  if command -v mandb >/dev/null 2>&1; then
    mandb -q 2>/dev/null || true
  fi
fi

mkdir -p "$COMPDIR"
"$BIN_PATH" completion bash > "$COMPDIR/$BINARY"
chmod 644 "$COMPDIR/$BINARY"

echo
echo "Installed:"
echo "  - $BINDIR/$BINARY"
echo "  - $MANDIR/$BINARY.1"
echo "  - $COMPDIR/$BINARY"
echo
if [[ ":$PATH:" != *":$BINDIR:"* ]]; then
  echo "Note: $BINDIR is not on your PATH."
  echo "  Add this to your shell rc (e.g. ~/.bashrc):"
  echo "    export PATH=\"$BINDIR:\$PATH\""
fi
echo "Run 'hash -r' or restart your shell."
echo "Reload completions: restart your shell, or source the completion file."
