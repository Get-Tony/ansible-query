#!/usr/bin/env bash
# Run ansible-query unit tests.
# Usage: ./scripts/test.sh [--race] [--cover]
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

RACE=""
COVER=""

usage() {
  echo "Usage: $0 [--race] [--cover]"
  echo "  --race   Enable race detector"
  echo "  --cover  Write coverage to coverage.out"
  exit 0
}

while [[ $# -gt 0 ]]; do
  case "$1" in
    -h|--help) usage ;;
    --race) RACE="-race"; shift ;;
    --cover) COVER="-coverprofile=coverage.out -covermode=atomic"; shift ;;
    *) echo "Unknown option: $1" >&2; exit 1 ;;
  esac
done

go test ./... $RACE $COVER
