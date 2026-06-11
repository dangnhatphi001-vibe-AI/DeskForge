package doctor

import (
	"fmt"
	"io"
	"strings"

	"github.com/dangnhatphi001/deskforge/internal/diag"
)

func PlanSafeFixes(report ScanReport) SafeFixPlan {
	commands := []diag.SuggestedCommand{
		{
			Label:      "Review failed user services",
			Command:    []string{"systemctl", "--user", "--failed"},
			Risk:       "Low: read-only service inspection.",
			DryRunOnly: true,
		},
		{
			Label:      "Review disk usage",
			Command:    []string{"df", "-h", "/"},
			Risk:       "Low: read-only storage inspection.",
			DryRunOnly: true,
		},
	}
	if report.Memory.SwapTotalKB == 0 {
		commands = append(commands, diag.SuggestedCommand{
			Label:      "Inspect zram devices",
			Command:    []string{"lsblk", "-o", "NAME,SIZE,TYPE", "/dev/zram0"},
			Risk:       "Low: read-only zram inspection; command may fail if zram is absent.",
			DryRunOnly: true,
		})
	}
	return SafeFixPlan{
		Message:  "Safe diagnostic commands and optional fixes. Use --apply to execute.",
		Commands: commands,
	}
}

func PrintSafeFixPlan(w io.Writer, plan SafeFixPlan) {
	fmt.Fprintln(w, "Doctor safe-fix plan")
	fmt.Fprintln(w)
	fmt.Fprintln(w, plan.Message)
	if len(plan.Commands) == 0 {
		return
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Commands:")
	for _, command := range plan.Commands {
		fmt.Fprintf(w, "  - %s\n", command.Label)
		fmt.Fprintf(w, "    command: %s\n", strings.Join(command.Command, " "))
		if command.Risk != "" {
			fmt.Fprintf(w, "    risk: %s\n", command.Risk)
		}
	}
}

// FormatDoctorPlan generates a detailed, readable plan from scan data.
func FormatDoctorPlan(report ScanReport, applyMode bool) string {
	var b strings.Builder

	b.WriteString("═══════════════════════════════════════\n")
	b.WriteString("       DOCTOR SAFE FIX PLAN\n")
	b.WriteString("═══════════════════════════════════════\n\n")

	mode := "plan-only"
	if applyMode {
		mode = "apply enabled"
	}
	b.WriteString(fmt.Sprintf("Mode: %s\n", mode))
	b.WriteString(fmt.Sprintf("Generated: %s\n\n", report.GeneratedAt.Format("2006-01-02 15:04:05")))

	// ── 1. System ──
	b.WriteString("── 1. System ──────────────────────────\n")
	b.WriteString(fmt.Sprintf("  OS:       %s\n", fallback(report.System.OSName, "unknown")))
	b.WriteString(fmt.Sprintf("  Kernel:   %s\n", fallback(report.System.Kernel, "unknown")))
	b.WriteString(fmt.Sprintf("  Session:  %s\n", fallback(report.Desktop.SessionType, "unknown")))
	b.WriteString(fmt.Sprintf("  Desktop:  %s\n", fallback(report.Desktop.Desktop, "unknown")))
	b.WriteString("  Action:   Read-only check. No system modification.\n\n")

	// ── 2. Hardware ──
	b.WriteString("── 2. Hardware ────────────────────────\n")
	b.WriteString(fmt.Sprintf("  CPU:      %s\n", fallback(report.System.CPUModel, "unknown")))
	b.WriteString(fmt.Sprintf("  RAM:      %s total, %s available\n",
		formatKB(report.Memory.MemTotalKB), formatKB(report.Memory.MemAvailableKB)))
	b.WriteString(fmt.Sprintf("  Swap:     %s total, %s free\n",
		formatKB(report.Memory.SwapTotalKB), formatKB(report.Memory.SwapFreeKB)))
	b.WriteString(fmt.Sprintf("  ZRAM:     %s\n", boolYesNo(report.System.ZramFound)))

	if report.Memory.MemTotalKB > 0 && report.Memory.MemTotalKB < 4*1024*1024 {
		b.WriteString("  ⚠ WARNING: Less than 4 GB RAM detected.\n")
		b.WriteString("    Suggestion: Use lightweight apps, avoid many Electron apps.\n")
	}
	if report.Memory.SwapTotalKB == 0 {
		b.WriteString("  ⚠ WARNING: No swap detected.\n")
		b.WriteString("    Suggestion: Consider zram or a swap file on low-RAM systems.\n")
	}
	b.WriteString("  Action:   No destructive hardware action.\n\n")

	// ── 3. Storage ──
	b.WriteString("── 3. Storage ─────────────────────────\n")
	for _, disk := range report.Storage {
		b.WriteString(fmt.Sprintf("  %s: %.1f%% used (%s free / %s total)\n",
			disk.Path, disk.UsedPercent, formatBytes(disk.FreeBytes), formatBytes(disk.TotalBytes)))
		if disk.UsedPercent >= 90 {
			b.WriteString("    ⚠ WARNING: Disk usage above 90%!\n")
			b.WriteString("    Safe actions: clean package cache, old thumbnails.\n")
		}
	}
	b.WriteString("  Action:   Read-only inspection. No file deletion.\n\n")

	// ── 4. Developer Tools ──
	b.WriteString("── 4. Developer Tools ─────────────────\n")
	for _, tool := range report.DeveloperTools {
		state := "MISSING"
		if tool.Found {
			state = "OK"
		}
		b.WriteString(fmt.Sprintf("  %-12s %s\n", tool.Name+":", state))
	}
	b.WriteString("  Action:   No action required.\n\n")

	// ── 5. Services ──
	b.WriteString("── 5. Services ────────────────────────\n")
	for _, svc := range report.Services {
		b.WriteString(fmt.Sprintf("  %-20s %s - %s\n", svc.Title+":", svc.Severity, svc.Message))
	}
	b.WriteString("  Safe actions: restart only whitelisted user services (pipewire, wireplumber).\n\n")

	// ── 6. Warnings ──
	if len(report.Warnings) > 0 {
		b.WriteString("── 6. Warnings ────────────────────────\n")
		for _, w := range report.Warnings {
			b.WriteString(fmt.Sprintf("  ⚠ %s: %s\n", w.Title, w.Message))
			for _, s := range w.Suggestions {
				b.WriteString(fmt.Sprintf("    → %s\n", s))
			}
		}
		b.WriteString("\n")
	}

	// ── 7. Safe Fix Commands ──
	plan := PlanSafeFixes(report)
	b.WriteString("── 7. Available Safe Fixes ────────────\n")
	for i, cmd := range plan.Commands {
		b.WriteString(fmt.Sprintf("  %d. %s\n", i+1, cmd.Label))
		b.WriteString(fmt.Sprintf("     Command: %s\n", strings.Join(cmd.Command, " ")))
		b.WriteString(fmt.Sprintf("     Risk:    %s\n", cmd.Risk))
	}
	b.WriteString("\n")

	// ── 8. Safety Notes ──
	b.WriteString("── 8. Safety Notes ────────────────────\n")
	b.WriteString("  • All destructive commands require explicit Apply Mode.\n")
	b.WriteString("  • In plan-only mode, no system changes are made.\n")
	b.WriteString("  • Commands are shown before applying.\n")
	b.WriteString("  • No user files, projects, or configs will be deleted.\n")
	b.WriteString("  • Only whitelisted services can be restarted.\n")
	b.WriteString("═══════════════════════════════════════\n")

	return b.String()
}

func formatKB(kb uint64) string {
	if kb == 0 {
		return "0 B"
	}
	mb := kb / 1024
	if mb == 0 {
		return fmt.Sprintf("%d KB", kb)
	}
	return fmt.Sprintf("%d MB", mb)
}

func formatBytes(bytes uint64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)
	switch {
	case bytes >= GB:
		return fmt.Sprintf("%.1f GB", float64(bytes)/float64(GB))
	case bytes >= MB:
		return fmt.Sprintf("%.1f MB", float64(bytes)/float64(MB))
	case bytes >= KB:
		return fmt.Sprintf("%.1f KB", float64(bytes)/float64(KB))
	default:
		return fmt.Sprintf("%d B", bytes)
	}
}

func boolYesNo(v bool) string {
	if v {
		return "enabled"
	}
	return "disabled"
}
