# DeskForge

[![Release](https://img.shields.io/github/v/release/dangnhatphi001-vibe-AI/DeskForge?label=Release)](https://github.com/dangnhatphi001-vibe-AI/DeskForge/releases)
![Go](https://img.shields.io/badge/Go-1.22-00ADD8?logo=go&logoColor=white)
![License](https://img.shields.io/badge/License-MIT-yellow)
![Platform](https://img.shields.io/badge/Platform-Linux-555?logo=linux&logoColor=white)
![CLI](https://img.shields.io/badge/Workflow-CLI--first-2ea44f)
![GUI](https://img.shields.io/badge/GUI-Fyne-1f6feb)
![Package](https://img.shields.io/badge/Package-.deb-a81d33?logo=debian&logoColor=white)
![Safety](https://img.shields.io/badge/Safety-Dry--run%20default-brightgreen)

DeskForge is a Linux desktop repair toolkit for diagnosing and fixing common desktop problems with a strict safety model.

## Features

| Module | Status | Description |
|--------|--------|-------------|
| **Audio** | ✅ Apply | Bluetooth headset profile switching (music/call), PipeWire/WirePlumber restart |
| **Doctor** | ✅ Apply | System health diagnostics, safe service restarts, thumbnail cache cleanup |
| **Display** | ✅ Apply | Electron/Wayland patch/restore with backup protection |

## Safety Model

DeskForge follows a strict safety-first approach:

- **Default is read-only**: All commands default to `--dry-run` (plan-only).
- **Explicit opt-in**: Actions require `--apply` flag or GUI confirmation dialog.
- **Path guards**: Only writes to `~/.local/share/applications` and `~/.local/state/deskforge`.
- **Backup before write**: Every file modification creates a `.deskforge.bak` backup.
- **Atomic writes**: Temp-file + rename prevents partial writes.
- **Rollback support**: Actions include rollback steps where possible.
- **Audit trail**: All actions logged to `~/.local/state/deskforge/history.jsonl`.
- **Service whitelist**: Only `pipewire`, `wireplumber`, `pipewire-pulse` can be auto-restarted.
- **No root escalation**: System service restart requires explicit `--include-bluetooth` flag.

See [docs/safety-model.md](docs/safety-model.md) for details.

## Install From GitHub

```bash
# Ubuntu/Debian build dependencies
sudo apt update
sudo apt install -y git make golang-go gcc pkg-config libgl-dev libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev

# Clone
git clone https://github.com/dangnhatphi001-vibe-AI/DeskForge.git
cd DeskForge

# Build CLI and GUI binaries
make build

# Install CLI globally
sudo install -m 0755 build/deskforge /usr/local/bin/deskforge

# Optional: install GUI binary globally
sudo install -m 0755 build/deskforge-gui /usr/local/bin/deskforge-gui

# Verify
deskforge --help
deskforge doctor scan
```

## Install From `.deb`

```bash
# Ubuntu/Debian build dependencies
sudo apt update
sudo apt install -y git golang-go gcc pkg-config dpkg-dev libgl-dev libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev

# Clone
git clone https://github.com/dangnhatphi001-vibe-AI/DeskForge.git
cd DeskForge

# Build the package
VERSION=0.3.0 bash scripts/package-deb.sh

# Install
sudo apt install /tmp/deskforge_0.3.0_$(dpkg --print-architecture).deb
```

## Build From Source

```bash
# Ubuntu/Debian build dependencies
sudo apt update
sudo apt install -y git make golang-go gcc pkg-config libgl-dev libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev

# Build
go mod tidy
go build -o build/deskforge ./cmd/deskforge
go build -o build/deskforge-gui ./cmd/deskforge-gui
```

## Commands

### Audio

```bash
deskforge audio status                    # Show audio tools, services, Bluetooth cards
deskforge audio music                     # Show music mode plan (dry-run)
deskforge audio music --apply             # Switch to A2DP music profile
deskforge audio call                      # Show call mode plan (dry-run)
deskforge audio call --apply              # Switch to HFP/HSP call profile
deskforge audio repair                    # Show repair plan (dry-run)
deskforge audio repair --apply            # Restart PipeWire + WirePlumber
deskforge audio repair --apply --include-bluetooth  # Also restart Bluetooth (requires root)
```

### Doctor

```bash
deskforge doctor scan                     # Run system health scan
deskforge doctor report --format text     # Text report
deskforge doctor report --format json     # JSON report
deskforge doctor fix --safe               # Show safe fix plan (dry-run)
deskforge doctor fix --safe --apply       # Apply safe fixes
```

### Display

```bash
deskforge display scan                    # Scan Electron/Chromium apps
deskforge display fix <app>               # Show Wayland patch plan (dry-run)
deskforge display fix <app> --apply       # Apply Wayland patch (with backup)
deskforge display restore <app>           # Show restore plan (dry-run)
deskforge display restore <app> --apply   # Restore from backup
```

### Global Flags

```bash
--dry-run       # Default: true. Print plan without applying.
--apply         # Execute the action plan.
--no-color      # Disable colored output.
--verbose       # Show technical details.
--timeout 5s    # Command timeout.
```

## GUI

```bash
deskforge gui
```

The GUI includes:
- **Dashboard**: Full scan and module status cards.
- **Audio**: Switch to Music/Call, Restart Audio Stack (with confirmation).
- **Doctor**: Run scan, show/apply safe fixes (with confirmation).
- **Display**: Scan apps, preview/apply patches, restore backups (with confirmation).
- **Reports**: Text, JSON, and Markdown report generation.
- **Settings**: Apply Mode toggle, verbose, theme.

To enable action execution in the GUI, toggle **Apply Mode** in Settings.

## Development

```bash
go mod tidy
go fmt ./...
go vet ./...
go test ./...
go build -o build/deskforge ./cmd/deskforge
go build -o build/deskforge-gui ./cmd/deskforge-gui
bash scripts/smoke-test.sh
```

## Architecture

See [docs/architecture.md](docs/architecture.md) for the full architecture overview.

```
internal/
  action/       Action executor framework (Plan → Apply with rollback)
  safety/       Path validation, backup, atomic writes, service whitelist
  audit/        JSONL action history
  audio/        Bluetooth/PipeWire diagnostics & fixes
  doctor/       System health diagnostics & safe fixes
  display/      Electron/Wayland diagnostics & fixes
  system/       Command runner abstraction (real & fake)
  gui/          Fyne desktop GUI
```

## Roadmap

| Version | Status | Features |
|---------|--------|----------|
| v0.2.1 | ✅ Released | Read-only scans, plan previews, GUI |
| v0.3.0 | ✅ Current | Audio apply, Doctor safe fixes, Display patch/restore |
| v0.4.0 | Planned | Enhanced doctor diagnostics, GPU/session detection |
| v0.5.0 | Planned | Display batch operations, profile import/export |
| v0.6.0 | Planned | Daemon mode, auto-fix triggers |

## License

MIT License. See [LICENSE](LICENSE) for details.
