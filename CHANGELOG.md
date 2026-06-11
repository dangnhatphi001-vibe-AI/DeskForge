# Changelog

All notable changes to DeskForge will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.3.0] - 2026-06-11

### Added
- **Audio apply**: Switch Bluetooth audio profiles (music/call) with `--apply` flag.
- **Audio repair**: Restart PipeWire and WirePlumber services safely. Optional Bluetooth restart with `--include-bluetooth`.
- **Doctor safe fixes**: Execute safe diagnostic commands and restart whitelisted failed user services with `--apply`.
- **Display fix/restore**: Apply Wayland patches and restore from backups with `--apply`.
- **Action executor framework** (`internal/action`): Plan/Step/Executor with rollback support.
- **Safety package** (`internal/safety`): Path validation, backup/rollback, atomic writes, service whitelist.
- **Audit logging** (`internal/audit`): JSONL action history at `~/.local/state/deskforge/history.jsonl`.
- **GUI Apply Mode**: Toggle in Settings to enable action execution with confirmation dialogs.
- **GUI Apply buttons**: Switch to Music, Switch to Call, Restart Audio Stack, Apply Patch, Restore Backup, Apply Safe Fixes.
- Confirmation dialogs before all destructive actions in GUI.
- Auto-refresh after apply operations in GUI.
- Schema version in doctor reports.
- `.gitignore`, `CHANGELOG.md`, `CONTRIBUTING.md`, `SECURITY.md`.
- CI workflow with `go fmt`, `go vet`, `go test`, build, and packaging.
- Architecture and safety model documentation.

### Changed
- Version bumped to 0.3.0.
- CLI `--apply` now executes real actions (was not-implemented in 0.2.1).
- Audio repair plan now supports actual service restarts.
- Doctor fix plan now supports safe service restarts and thumbnail cache clearing.
- Display fix/restore now performs real file operations with backup protection.
- GUI status bar shows current mode (plan-only vs apply enabled).
- Dashboard shows safety mode badge.
- Reports include current safety mode.

### Fixed
- Removed "V0.1" and "V0.2.1" references from help text and messages.

## [0.2.1] - 2026-06-01

### Added
- Initial public release.
- Audio status and profile inspection.
- Doctor scan with system health diagnostics.
- Display scan for Electron/Chromium apps.
- TUI interface.
- Fyne-based GUI.
- `.deb` packaging.
- Read-only/plan-only safety model.
