# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 0.3.x   | :white_check_mark: |
| 0.2.x   | :white_check_mark: |
| < 0.2   | :x:                |

## Reporting a Vulnerability

If you discover a security vulnerability in DeskForge, please report it responsibly:

1. **Do NOT open a public GitHub issue.**
2. Email the maintainer directly (see README for contact).
3. Include:
   - Description of the vulnerability
   - Steps to reproduce
   - Potential impact
   - Suggested fix (if any)

## Security Design Principles

DeskForge follows these security principles:

### No Unprompted Changes
- All destructive actions require explicit `--apply` flag (CLI) or confirmation dialog (GUI).
- Default mode is read-only/plan-only.

### Path Restrictions
- File writes are restricted to user-local directories:
  - `~/.local/share/applications` (desktop files)
  - `~/.local/state/deskforge` (audit logs)
- System directories (`/usr/share/applications`, `/etc`) are never written to directly.

### Backup Protection
- Every file modification creates a `.deskforge.bak` backup before writing.
- Rollback is available for all file-based operations.

### Atomic Operations
- File writes use temp-file + rename pattern to prevent corruption.

### Audit Trail
- All applied actions are logged to `~/.local/state/deskforge/history.jsonl`.
- Logs include timestamp, module, action, success/failure, and duration.

### No Root Escalation
- DeskForge does not request or store sudo credentials.
- Actions requiring root are clearly marked and require explicit user action.
- Bluetooth system service restart is opt-in only (`--include-bluetooth`).

### Service Whitelist
- Only pre-approved user services can be restarted automatically:
  - `pipewire`
  - `wireplumber`
  - `pipewire-pulse`
- System services require explicit root confirmation.
