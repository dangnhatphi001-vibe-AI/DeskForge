# Contributing to DeskForge

Thank you for your interest in contributing to DeskForge!

## Getting Started

1. Fork the repository.
2. Clone your fork:
   ```bash
   git clone https://github.com/YOUR_USERNAME/deskforge.git
   cd deskforge
   ```
3. Install dependencies:
   - Go 1.22+
   - Fyne GUI dependencies (OpenGL, X11/Wayland dev headers)
   ```bash
   # Ubuntu/Debian
   sudo apt install libgl-dev libx11-dev libxcursor-dev libxrandr-dev libxinerama-dev libxi-dev
   ```
4. Build:
   ```bash
   make build
   ```
5. Run tests:
   ```bash
   make test
   ```

## Development Workflow

1. Create a feature branch from `main`.
2. Make your changes.
3. Ensure all checks pass:
   ```bash
   go fmt ./...
   go vet ./...
   go test ./...
   ```
4. Submit a pull request.

## Code Guidelines

- Follow standard Go conventions (`gofmt`, `go vet`).
- Keep the safety model: no writes without `--apply` in CLI, no writes without confirmation in GUI.
- Every file write must have a backup or explicit no-rollback reason.
- New actions must support `Plan()` and `Apply()` phases.
- Write tests for new functionality.
- Update documentation for user-facing changes.

## Safety Model

DeskForge follows a strict safety model:

- **Default is read-only**: All commands default to `--dry-run` (plan-only).
- **Explicit opt-in**: Actions require `--apply` flag or GUI confirmation.
- **Path guards**: Only write to user-local paths (`~/.local/share/applications`, `~/.local/state/deskforge`).
- **Backup before write**: Every file modification creates a `.deskforge.bak` backup.
- **Atomic writes**: File modifications use temp-file + rename.
- **Rollback support**: Actions include rollback steps where possible.
- **Audit trail**: All applied actions are logged to `~/.local/state/deskforge/history.jsonl`.

## Reporting Issues

- Use GitHub Issues.
- Include: OS, Go version, steps to reproduce, expected vs actual behavior.
- For security issues, see [SECURITY.md](SECURITY.md).

## License

By contributing, you agree that your contributions will be licensed under the MIT License.
