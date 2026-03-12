#!/usr/bin/env bash
# Remove build artifacts and generated outputs.
# Usage: ./scripts/clean.sh
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

BUILD_DIR="${BUILD_DIR:-build}"

rm -rf "$BUILD_DIR"
rm -f coverage.out
rm -f ansible-query ansible-query.sha256

echo "Cleaned."
