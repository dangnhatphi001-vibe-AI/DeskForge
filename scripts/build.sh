#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

mkdir -p build

# Build flags: strip debug symbols, trim paths for smaller binaries
LDFLAGS="-s -w"

echo "Building deskforge..."
go build -ldflags="${LDFLAGS}" -trimpath -o build/deskforge ./cmd/deskforge

echo "Building deskforge-gui..."
go build -ldflags="${LDFLAGS}" -trimpath -o build/deskforge-gui ./cmd/deskforge-gui

echo "Build complete:"
ls -lh build/
