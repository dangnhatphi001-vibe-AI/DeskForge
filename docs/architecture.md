# DeskForge Architecture

## Overview

DeskForge is a CLI-first Linux desktop repair toolkit with three diagnostic modules:

```
cmd/deskforge/          CLI entry point
cmd/deskforge-gui/      GUI helper binary
internal/
  app/                  CLI command tree (Cobra)
  action/               Action executor framework (Plan → Apply)
  audit/                JSONL audit logging
  safety/               Path validation, backup, atomic writes
  audio/                Bluetooth/PipeWire audio diagnostics & fixes
  doctor/               System health diagnostics & safe fixes
  display/              Electron/Wayland display diagnostics & fixes
  diag/                 Shared diagnostic types (CheckResult, Severity)
  system/               Command runner abstraction (real & fake)
  report/               Output formatters (text, JSON, markdown)
  gui/                  Fyne desktop GUI
  tui/                  Bubble Tea TUI
```

## Core Principles

1. **Safety first**: No writes without explicit `--apply` or GUI confirmation.
2. **Two-phase actions**: `Plan()` reads system state; `Apply()` executes changes.
3. **Path guards**: Only write under `~/.local/` user directories.
4. **Backup before write**: Every file modification has a `.deskforge.bak` backup.
5. **Atomic writes**: Temp file + rename prevents partial writes.
6. **Audit trail**: All actions logged to `~/.local/state/deskforge/history.jsonl`.

## Module Architecture

### Audio Module (`internal/audio/`)
- **Detection**: Parses `pactl list cards`, `wpctl status`, checks services.
- **Plan**: Builds profile switch or service restart plan with rollback steps.
- **Apply**: Executes `pactl set-card-profile` or `systemctl restart` with verification.
- **Verify**: Re-checks state after apply to confirm success.

### Doctor Module (`internal/doctor/`)
- **Scan**: Reads `/proc/meminfo`, `/proc/cpuinfo`, `/etc/os-release`, disk stats, services.
- **Plan**: Identifies safe fixes from whitelist (failed user services, thumbnail cache).
- **Apply**: Executes safe commands only; no package installs, no file deletions outside whitelist.

### Display Module (`internal/display/`)
- **Scan**: Searches `.desktop` files, identifies Electron/Chromium apps.
- **Plan**: Builds copy → backup → patch sequence for Wayland flags.
- **Apply**: Atomic file operations with path validation.
- **Restore**: Restores from `.deskforge.bak` backup.

## Action Executor (`internal/action/`)

The executor runs action plans with safety checks:

```
Plan(steps) → Executor.Run() → Result(success, applied, failed, rolled_back)
```

Each step has:
- `Description`: Human-readable summary
- `Command`: Shell command to execute
- `Risk`: low / medium / high
- `RequiresRoot`: Boolean flag
- `Rollback`: Optional rollback step

On failure, the executor automatically runs rollback steps in reverse order.

## Safety Package (`internal/safety/`)

- `ValidateWritePath(path)`: Ensures path is under user home
- `ValidatePathUnderDir(path, dir)`: Ensures path is under specific directory
- `BackupFile(path)`: Creates `.deskforge.bak` backup
- `RollbackFile(original, backup)`: Restores from backup
- `AtomicWrite(path, data, perm)`: Temp file + rename write
- `IsSafeService(service)`: Checks against whitelist
- `SafeServices`: `[pipewire, wireplumber, pipewire-pulse]`

## GUI Architecture

The GUI uses Fyne v2 with:
- Sidebar navigation (Dashboard, Audio, Doctor, Display, Reports, Settings)
- State management via thread-safe `AppState`
- Async task execution with `runTask()`
- Apply Mode toggle in Settings
- Confirmation dialogs before all destructive actions
- Auto-refresh after apply operations
