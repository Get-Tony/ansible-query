#!/usr/bin/env bash
# Uninstall ansible-query from PREFIX.
# Usage: ./scripts/uninstall.sh [--prefix /usr/local]
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

BINARY="ansible-query"
PREFIX="${PREFIX:-/usr/local}"

usage() {
  echo "Usage: $0 [--prefix PREFIX]"
  echo "  --prefix  Install prefix (default: /usr/local)"
  echo "Environment: PREFIX"
  exit 0
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -h|--help) usage ;;
    --prefix) [[ $# -lt 2 ]] && { echo "Missing argument for --prefix" >&2; exit 1; }; PREFIX="$2"; shift 2 ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
  esac
done

BINDIR="$PREFIX/bin"
MANDIR="$PREFIX/share/man/man1"
COMPDIR="$PREFIX/share/bash-completion/completions"

removed=0
if [[ -f "$BINDIR/$BINARY" ]]; then
  rm -f "$BINDIR/$BINARY"
  echo "Removed $BINDIR/$BINARY"
  removed=1
fi

if [[ -f "$MANDIR/$BINARY.1" ]]; then
  rm -f "$MANDIR/$BINARY.1"
  echo "Removed $MANDIR/$BINARY.1"
  removed=1
  if command -v mandb >/dev/null 2>&1; then
    mandb -q 2>/dev/null || true
  fi
fi

if [[ -f "$COMPDIR/$BINARY" ]]; then
  rm -f "$COMPDIR/$BINARY"
  echo "Removed $COMPDIR/$BINARY"
  removed=1
fi

if [[ $removed -eq 0 ]]; then
  echo "No ansible-query files found under $PREFIX."
fi
