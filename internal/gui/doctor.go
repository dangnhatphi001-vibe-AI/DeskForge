package gui

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/dangnhatphi001/deskforge/internal/doctor"
	"github.com/dangnhatphi001/deskforge/internal/report"
)

type doctorWidgets struct {
	system   *widget.Label
	hardware *widget.Label
	storage  *widget.Label
	tools    *widget.Label
	warnings *widget.Label
}

func (u *ui) buildDoctorPage() fyne.CanvasObject {
	u.doctor.system = muted("No scan yet.")
	u.doctor.hardware = muted("No scan yet.")
	u.doctor.storage = muted("No scan yet.")
	u.doctor.tools = muted("No scan yet.")
	u.doctor.warnings = muted("No warnings yet.")

	// Scan actions
	scanSection := container.NewHBox(
		primaryButton("🩺  Run Doctor Scan", func() {
			u.runTask("Running doctor scan...", func(ctx context.Context) error {
				scan, err := doctor.NewScanner(u.runner).Scan(ctx)
				u.state.SetDoctorReport(scan, err)
				return nil
			}, nil)
		}),
		widget.NewButton("📋  Show Safe Fix Plan", func() {
			snapshot := u.state.Snapshot()
			if snapshot.DoctorReport == nil {
				u.showTextDialog("Doctor Safe Fix Plan", "No doctor scan result yet.\n\nPlease run Doctor Scan first by clicking \"Run Doctor Scan\".")
				return
			}
			planText := doctor.FormatDoctorPlan(*snapshot.DoctorReport, snapshot.ApplyMode)
			u.showTextDialog("Doctor Safe Fix Plan", planText)
		}),
		widget.NewButton("📄  Copy Text Report", func() {
			u.copyText(u.currentTextReport())
		}),
		widget.NewButton("📊  Show JSON Report", func() {
			text, err := u.currentJSONReport()
			if err != nil {
				u.showTextDialog("JSON Report", err.Error())
				return
			}
			u.showTextDialog("JSON Report", text)
		}),
	)

	// Apply actions
	applySection := container.NewHBox(
		dangerButton("🔧  Apply Safe Fixes", func() {
			if !u.state.Snapshot().ApplyMode {
				u.showTextDialog("Apply Mode Disabled", "Enable Apply Mode in Settings to execute safe fixes.")
				return
			}
			snapshot := u.state.Snapshot()
			if snapshot.DoctorReport == nil {
				u.showTextDialog("Apply Safe Fixes", "Run Doctor Scan first.")
				return
			}
			u.showConfirmDialog("Apply Safe Fixes?",
				"This will execute safe diagnostic commands and may clear thumbnail cache.",
				func() {
					u.runTask("Applying safe fixes...", func(ctx context.Context) error {
						plan, _ := doctor.BuildSafeFixPlan(ctx, u.runner, *snapshot.DoctorReport)
						for _, step := range plan.Steps {
							if len(step.Command) > 0 {
								_, _ = u.runner.Run(ctx, step.Command[0], step.Command[1:]...)
							}
						}
						restarted, _ := doctor.RestartFailedUserServices(ctx, u.runner)
						if len(restarted) > 0 {
							scan, err := doctor.NewScanner(u.runner).Scan(ctx)
							u.state.SetDoctorReport(scan, err)
						}
						return nil
					}, func() {
						u.runTask("Rescanning...", func(ctx context.Context) error {
							scan, err := doctor.NewScanner(u.runner).Scan(ctx)
							u.state.SetDoctorReport(scan, err)
							return nil
						}, nil)
					})
				})
		}),
	)

	page := container.NewVBox(
		pageHeader("🩺  Doctor", "System health diagnostics and safe remediation"),
		scanSection,
		widget.NewSeparator(),
		container.NewVBox(
			widget.NewLabelWithStyle("Actions (requires Apply Mode)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			applySection,
		),
		widget.NewSeparator(),
		container.NewGridWithColumns(2,
			sectionCard("💻  System", "OS, kernel, session, desktop", u.doctor.system),
			sectionCard("⚙️  Hardware", "CPU, RAM, swap, zram", u.doctor.hardware),
		),
		container.NewGridWithColumns(2,
			sectionCard("💾  Storage", "Root and home usage", u.doctor.storage),
			sectionCard("🧰  Developer Tools", "Common development commands", u.doctor.tools),
		),
		sectionCard("⚠️  Warnings", "Beginner-friendly diagnostics", u.doctor.warnings),
	)
	return container.NewVScroll(container.NewPadded(page))
}

func (u *ui) refreshDoctor() {
	snapshot := u.state.Snapshot()
	if u.doctor.system == nil {
		return
	}
	if snapshot.DoctorReport == nil {
		u.doctor.system.SetText("No scan yet.")
		u.doctor.hardware.SetText("No scan yet.")
		u.doctor.storage.SetText("No scan yet.")
		u.doctor.tools.SetText("No scan yet.")
		u.doctor.warnings.SetText("No warnings yet.")
		return
	}
	report := snapshot.DoctorReport
	u.doctor.system.SetText(formatDoctorSystem(*report))
	u.doctor.hardware.SetText(formatDoctorHardware(*report))
	u.doctor.storage.SetText(formatDoctorStorage(report.Storage))
	u.doctor.tools.SetText(formatDoctorTools(report.DeveloperTools))
	u.doctor.warnings.SetText(formatWarnings(report.Warnings))
}

func formatDoctorSystem(report doctor.ScanReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "OS: %s\n", fallback(report.System.OSName, "unknown"))
	fmt.Fprintf(&b, "Kernel: %s\n", fallback(report.System.Kernel, "unknown"))
	fmt.Fprintf(&b, "Session type: %s\n", fallback(report.Desktop.SessionType, "unknown"))
	fmt.Fprintf(&b, "Desktop environment: %s", fallback(report.Desktop.Desktop, "unknown"))
	return b.String()
}

func formatDoctorHardware(report doctor.ScanReport) string {
	return fmt.Sprintf("CPU: %s\nRAM total: %s\nRAM available: %s\nSwap total: %s\nSwap free: %s\nZRAM: %s",
		fallback(report.System.CPUModel, "unknown"),
		mb(report.Memory.MemTotalKB),
		mb(report.Memory.MemAvailableKB),
		mb(report.Memory.SwapTotalKB),
		mb(report.Memory.SwapFreeKB),
		formatBool(report.System.ZramFound),
	)
}

func formatDoctorStorage(disks []doctor.StorageInfo) string {
	if len(disks) == 0 {
		return "No storage data available."
	}
	var b strings.Builder
	for _, disk := range disks {
		fmt.Fprintf(&b, "%s: %.1f%% used\n", disk.Path, disk.UsedPercent)
	}
	return strings.TrimSpace(b.String())
}

func formatDoctorTools(tools []doctor.ToolInfo) string {
	var b strings.Builder
	for _, tool := range tools {
		state := "Missing"
		if tool.Found {
			state = "OK"
		}
		fmt.Fprintf(&b, "%s: %s", tool.Name, state)
		if tool.Path != "" {
			fmt.Fprintf(&b, " (%s)", tool.Path)
		}
		b.WriteByte('\n')
	}
	return strings.TrimSpace(b.String())
}

func (u *ui) currentTextReport() string {
	snapshot := u.state.Snapshot()
	var b bytes.Buffer
	if snapshot.DoctorReport != nil {
		doctor.PrintScan(&b, *snapshot.DoctorReport)
	} else {
		b.WriteString("Doctor report is not available. Run Doctor Scan first.\n")
	}
	return b.String()
}

func (u *ui) currentJSONReport() (string, error) {
	snapshot := u.state.Snapshot()
	if snapshot.DoctorReport == nil {
		return "", fmt.Errorf("doctor report is not available; run Doctor Scan first")
	}
	return report.JSON(*snapshot.DoctorReport)
}

func fallback(value, replacement string) string {
	if value == "" {
		return replacement
	}
	return value
}
