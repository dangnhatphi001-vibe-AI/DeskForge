# DeskForge Safety Model

## Overview

DeskForge follows a strict safety model that prevents accidental system modifications.
Every destructive action requires explicit user opt-in.

## Safety Layers

### Layer 1: Default Read-Only Mode

**CLI**: All commands default to `--dry-run` mode.
```bash
deskforge audio music          # Shows plan only
deskforge audio music --apply  # Executes the switch
```

**GUI**: Apply Mode is disabled by default. Toggle in Settings to enable.

### Layer 2: Path Guards

File writes are restricted to user-local directories:

| Allowed Path | Purpose |
|---|---|
| `~/.local/share/applications` | Desktop file patches |
| `~/.local/state/deskforge` | Audit logs |
| `~/.cache` | Cache operations (thumbnail cleanup) |

System directories are **never** written to:
- `/usr/share/applications` — read-only; copied to user-local before patching
- `/etc/` — never touched
- `/var/` — never touched

### Layer 3: Backup Before Write

Every file modification:
1. Creates a `.deskforge.bak` backup of the original file
2. Writes the new content atomically (temp file + rename)
3. Provides rollback capability

### Layer 4: Atomic Writes

File writes use the temp-file + rename pattern:
1. Write to a temporary file in the same directory
2. Set permissions
3. Rename to target path

This prevents partial writes if the process is interrupted.

### Layer 5: Service Whitelist

Only pre-approved user services can be restarted:

| Service | Scope | Risk |
|---|---|---|
| `pipewire` | User | Low |
| `wireplumber` | User | Low |
| `pipewire-pulse` | User | Low |
| `bluetooth` | System | Medium (requires root) |

### Layer 6: Confirmation

**CLI**: Requires explicit `--apply` flag.

**GUI**: Shows confirmation dialog with:
- Action description
- Expected changes
- Risk level
- Cancel/Confirm buttons

### Layer 7: Audit Trail

All applied actions are logged to `~/.local/state/deskforge/history.jsonl`:
```json
{
  "timestamp": "2026-06-11T10:30:00Z",
  "module": "audio",
  "action": "music-profile",
  "success": true,
  "applied": 1,
  "duration": "150ms"
}
```

## Rollback Support

Actions include rollback steps where possible:

| Action | Rollback |
|---|---|
| Audio profile switch | Restore previous profile |
| Display patch | Restore from `.deskforge.bak` |
| Service restart | N/A (services restart is idempotent) |

## What DeskForge Will NOT Do

- ❌ Install or remove packages
- ❌ Delete user files (except thumbnail cache with explicit opt-in)
- ❌ Modify system configuration files
- ❌ Run as a daemon or background service
- ❌ Auto-fix without user confirmation
- ❌ Write outside user-local directories
- ❌ Store or transmit credentials
