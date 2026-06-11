#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT_DIR"

VERSION="${VERSION:-0.3.0}"
ARCH="${ARCH:-$(dpkg --print-architecture)}"
PKG_ROOT="$ROOT_DIR/build/debroot"
OUT="$ROOT_DIR/build/deskforge_${VERSION}_${ARCH}.deb"

rm -rf "$PKG_ROOT"
mkdir -p "$PKG_ROOT/DEBIAN"
mkdir -p "$PKG_ROOT/usr/bin"
mkdir -p "$PKG_ROOT/usr/lib/deskforge"
mkdir -p "$PKG_ROOT/usr/share/applications"
mkdir -p "$PKG_ROOT/usr/share/deskforge"

go build -ldflags="-s -w" -trimpath -o build/deskforge ./cmd/deskforge
go build -ldflags="-s -w" -trimpath -o build/deskforge-gui ./cmd/deskforge-gui
install -m 0755 build/deskforge "$PKG_ROOT/usr/bin/deskforge"
install -m 0755 build/deskforge-gui "$PKG_ROOT/usr/lib/deskforge/deskforge-gui"
install -m 0644 packaging/deb/deskforge.desktop "$PKG_ROOT/usr/share/applications/deskforge.desktop"
cp -R profiles "$PKG_ROOT/usr/share/deskforge/profiles"

if [[ -f assets/deskforge.png ]]; then
  mkdir -p "$PKG_ROOT/usr/share/icons/hicolor/256x256/apps"
  install -m 0644 assets/deskforge.png "$PKG_ROOT/usr/share/icons/hicolor/256x256/apps/deskforge.png"
fi

sed \
  -e "s/^Version:.*/Version: ${VERSION}/" \
  -e "s/^Architecture:.*/Architecture: ${ARCH}/" \
  packaging/deb/control > "$PKG_ROOT/DEBIAN/control"

mkdir -p build
dpkg-deb --build --root-owner-group "$PKG_ROOT" "$OUT"
chmod 644 "$OUT" 2>/dev/null || true

# Copy to /tmp for clean install (avoids _apt permission warnings on external drives)
TMP_DEB="/tmp/$(basename "$OUT")"
cp "$OUT" "$TMP_DEB"
chmod 644 "$TMP_DEB" 2>/dev/null || true

echo ""
echo "Built: $OUT"
echo "Install with: sudo apt install $TMP_DEB"
