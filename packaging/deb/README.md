# DeskForge Debian Packaging

Build the package without root:

```bash
scripts/package-deb.sh
```

Override version or architecture when needed:

```bash
VERSION=0.3.0 ARCH=amd64 scripts/package-deb.sh
```

The output package is written to `build/deskforge_${VERSION}_${ARCH}.deb`.
