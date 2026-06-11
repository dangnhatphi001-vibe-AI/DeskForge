#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

echo "=== Smoke Test ==="

# Build with optimized flags
LDFLAGS="-s -w"

go build -ldflags="${LDFLAGS}" -trimpath -o build/deskforge ./cmd/deskforge
go build -ldflags="${LDFLAGS}" -trimpath -o build/deskforge-gui ./cmd/deskforge-gui

echo "1. Version"
build/deskforge version

echo ""
echo "2. GUI help"
build/deskforge gui --help

echo ""
echo "3. Doctor scan"
build/deskforge doctor scan

echo ""
echo "4. Audio status"
build/deskforge audio status

echo ""
echo "5. Display scan"
build/deskforge display scan

echo ""
echo "6. TUI help"
build/deskforge tui --help

echo ""
echo "=== All smoke tests passed ==="
