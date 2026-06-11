package display

import (
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/dangnhatphi001/deskforge/internal/system"
)

func BuildFixPlan(apps []ElectronApp, query string) (DisplayPlan, error) {
	app, ok := matchApp(apps, query)
	if !ok {
		return DisplayPlan{}, fmt.Errorf("no matching Electron app found for %q", query)
	}
	target := targetPath(app.Entry.Path)
	backup := target + ".deskforge.bak"
	patched := PatchExecForWayland(app.Entry.Exec)
	ops := []string{}
	if app.NeedsUserCopy {
		ops = append(ops, fmt.Sprintf("Would copy %s to %s before editing.", app.Entry.Path, target))
	}
	ops = append(ops, fmt.Sprintf("Would create backup %s.", backup))
	if app.AlreadyPatched {
		ops = append(ops, "Exec line already contains Wayland flags; no Exec change is needed.")
	} else {
		ops = append(ops, "Would update only the Exec line with missing Wayland flags.")
	}
	return DisplayPlan{
		AppName:      app.Entry.Name,
		SourcePath:   app.Entry.Path,
		TargetPath:   target,
		BackupPath:   backup,
		OriginalExec: app.Entry.Exec,
		PlannedExec:  patched,
		Operations:   ops,
	}, nil
}

func BuildRestorePlan(apps []ElectronApp, query string) (DisplayPlan, error) {
	app, ok := matchApp(apps, query)
	if !ok {
		return DisplayPlan{}, fmt.Errorf("no matching Electron app found for %q", query)
	}
	target := targetPath(app.Entry.Path)
	backup := target + ".deskforge.bak"
	return DisplayPlan{
		AppName:    app.Entry.Name,
		SourcePath: app.Entry.Path,
		TargetPath: target,
		BackupPath: backup,
		Operations: []string{
			fmt.Sprintf("Would restore %s from %s.", target, backup),
			"Would only restore a user-local backup; system desktop files are never edited directly.",
		},
	}, nil
}

func PrintScan(w io.Writer, apps []ElectronApp) {
	fmt.Fprintln(w, "Display scan")
	fmt.Fprintln(w)
	if len(apps) == 0 {
		fmt.Fprintln(w, "No likely Electron/Chromium desktop apps detected.")
		return
	}
	for _, app := range apps {
		name := app.Entry.Name
		if name == "" {
			name = filepath.Base(app.Entry.Path)
		}
		fmt.Fprintf(w, "- %s\n", name)
		fmt.Fprintf(w, "  path: %s\n", app.Entry.Path)
		fmt.Fprintf(w, "  exec: %s\n", app.Entry.Exec)
		fmt.Fprintf(w, "  status: %s\n", app.Status)
	}
}

func PrintPlan(w io.Writer, title string, plan DisplayPlan) {
	fmt.Fprintln(w, title)
	fmt.Fprintln(w)
	if plan.AppName != "" {
		fmt.Fprintf(w, "App: %s\n", plan.AppName)
	}
	fmt.Fprintf(w, "Source: %s\n", plan.SourcePath)
	if plan.TargetPath != "" {
		fmt.Fprintf(w, "Target: %s\n", plan.TargetPath)
	}
	if plan.BackupPath != "" {
		fmt.Fprintf(w, "Backup: %s\n", plan.BackupPath)
	}
	if plan.OriginalExec != "" {
		fmt.Fprintf(w, "Original Exec: %s\n", plan.OriginalExec)
	}
	if plan.PlannedExec != "" {
		fmt.Fprintf(w, "Planned Exec: %s\n", plan.PlannedExec)
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Operations:")
	for _, op := range plan.Operations {
		fmt.Fprintf(w, "  - %s\n", op)
	}
}

// FormatDisplayPlan generates a detailed, readable display fix/restore plan.
func FormatDisplayPlan(title string, plan DisplayPlan) string {
	var b strings.Builder

	b.WriteString("═══════════════════════════════════════\n")
	b.WriteString(fmt.Sprintf("       %s\n", strings.ToUpper(title)))
	b.WriteString("═══════════════════════════════════════\n\n")

	// App info
	b.WriteString("── Application ───────────────────────\n")
	if plan.AppName != "" {
		b.WriteString(fmt.Sprintf("  Name:   %s\n", plan.AppName))
	}
	b.WriteString(fmt.Sprintf("  Source: %s\n", plan.SourcePath))
	if plan.TargetPath != "" {
		b.WriteString(fmt.Sprintf("  Target: %s\n", plan.TargetPath))
	}
	if plan.BackupPath != "" {
		b.WriteString(fmt.Sprintf("  Backup: %s\n", plan.BackupPath))
	}

	// Exec diff
	if plan.OriginalExec != "" || plan.PlannedExec != "" {
		b.WriteString("\n── Exec Line Change ──────────────────\n")
		if plan.OriginalExec != "" {
			b.WriteString(fmt.Sprintf("  Current:  %s\n", plan.OriginalExec))
		}
		if plan.PlannedExec != "" {
			b.WriteString(fmt.Sprintf("  Planned:  %s\n", plan.PlannedExec))
		}
		if plan.OriginalExec == plan.PlannedExec && plan.OriginalExec != "" {
			b.WriteString("  Status:   Already patched — no change needed.\n")
		}
	}

	// Operations
	if len(plan.Operations) > 0 {
		b.WriteString("\n── Operations ────────────────────────\n")
		for i, op := range plan.Operations {
			b.WriteString(fmt.Sprintf("  %d. %s\n", i+1, op))
		}
	}

	// Safety notes
	b.WriteString("\n── Safety Notes ──────────────────────\n")
	b.WriteString("  • System desktop files are never modified directly.\n")
	b.WriteString("  • User-local copy is created before patching.\n")
	b.WriteString("  • Backup (.deskforge.bak) is created before any write.\n")
	b.WriteString("  • All operations require explicit Apply Mode.\n")
	b.WriteString("  • Restore only works from user-local backups.\n")
	b.WriteString("═══════════════════════════════════════\n")

	return b.String()
}

func matchApp(apps []ElectronApp, query string) (ElectronApp, bool) {
	query = strings.ToLower(strings.TrimSpace(query))
	for _, app := range apps {
		name := strings.ToLower(app.Entry.Name)
		base := strings.ToLower(filepath.Base(app.Entry.Path))
		if strings.Contains(name, query) || strings.Contains(base, query) {
			return app, true
		}
	}
	return ElectronApp{}, false
}

func targetPath(path string) string {
	if system.IsUserApplicationPath(path) {
		return path
	}
	userDir := system.UserApplicationsDir()
	if userDir == "" {
		return path
	}
	return filepath.Join(userDir, filepath.Base(path))
}
