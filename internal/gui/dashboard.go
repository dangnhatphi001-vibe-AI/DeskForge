package gui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/dangnhatphi001/deskforge/internal/audio"
)

type dashboardWidgets struct {
	progress       *widget.Label
	lastScan       *widget.Label
	audioStatus    *widget.Label
	audioSummary   *widget.Label
	doctorStatus   *widget.Label
	doctorSummary  *widget.Label
	displayStatus  *widget.Label
	displaySummary *widget.Label
	recent         *widget.Label
}

func (u *ui) buildDashboardPage() fyne.CanvasObject {
	u.dashboard.progress = muted("Ready.")
	u.dashboard.lastScan = muted("Last scan: not run yet")
	u.dashboard.audioStatus = widget.NewLabel("Unknown")
	u.dashboard.audioSummary = muted("Run a scan to inspect Bluetooth and PipeWire status.")
	u.dashboard.doctorStatus = widget.NewLabel("Unknown")
	u.dashboard.doctorSummary = muted("Run a scan to inspect system health.")
	u.dashboard.displayStatus = widget.NewLabel("Unknown")
	u.dashboard.displaySummary = muted("Run a scan to inspect Electron/Chromium launchers.")
	u.dashboard.recent = muted("No major warnings detected.")

	// Hero section with gradient-like background
	heroBg := canvas.NewRectangle(colorPrimaryBg)
	heroBg.CornerRadius = 16
	heroInner := container.NewPadded(
		container.NewVBox(
			heading("Welcome to DeskForge"),
			subheading("Linux desktop repair toolkit — diagnose and fix with confidence"),
			container.NewHBox(
				primaryButton("🔍  Run Full Scan", u.runFullScan),
				badge("Safe by default"),
			),
			u.dashboard.lastScan,
		),
	)
	hero := container.NewMax(heroBg, heroInner)

	// Status cards in a 3-column grid
	cards := container.NewGridWithColumns(3,
		u.modernDashboardCard("🎵", "Audio", "Bluetooth & PipeWire", u.dashboard.audioStatus, u.dashboard.audioSummary, func() { u.showPage(1) }),
		u.modernDashboardCard("🩺", "Doctor", "System Health", u.dashboard.doctorStatus, u.dashboard.doctorSummary, func() { u.showPage(2) }),
		u.modernDashboardCard("🖥", "Display", "Electron & Wayland", u.dashboard.displayStatus, u.dashboard.displaySummary, func() { u.showPage(3) }),
	)

	// Recent diagnostics
	recentSection := widget.NewCard("Recent Diagnostics", "Top warnings from the latest scan",
		container.NewVBox(
			u.dashboard.recent,
			u.dashboard.progress,
		),
	)

	page := container.NewVBox(
		hero,
		cards,
		recentSection,
	)
	return container.NewVScroll(container.NewPadded(page))
}

func (u *ui) modernDashboardCard(icon, title, subtitle string, status *widget.Label, summary *widget.Label, action func()) fyne.CanvasObject {
	status.TextStyle = fyne.TextStyle{Bold: true}

	headerRow := container.NewHBox(
		canvas.NewText(icon, colorPrimary),
		widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
	)

	content := container.NewVBox(
		headerRow,
		subheading(subtitle),
		widget.NewSeparator(),
		status,
		summary,
		widget.NewButton("Open "+title, action),
	)

	return widget.NewCard("", "", content)
}

func (u *ui) refreshDashboard() {
	snapshot := u.state.Snapshot()
	if u.dashboard.audioStatus == nil {
		return
	}
	audioState := audioSummary(snapshot.AudioStatus)
	doctorState := doctorSummary(snapshot.DoctorReport)
	displayState := displaySummary(snapshot.DisplayApps)
	u.dashboard.audioStatus.SetText(audioState)
	u.dashboard.doctorStatus.SetText(doctorState)
	u.dashboard.displayStatus.SetText(displayState)
	u.dashboard.audioSummary.SetText(dashboardAudioSummary(snapshot))
	u.dashboard.doctorSummary.SetText(dashboardDoctorSummary(snapshot))
	u.dashboard.displaySummary.SetText(dashboardDisplaySummary(snapshot))
	u.dashboard.recent.SetText(dashboardRecentDiagnostics(snapshot))
	u.dashboard.lastScan.SetText(lastScanText(snapshot))
	if snapshot.Busy {
		u.dashboard.progress.SetText(snapshot.LastError)
		return
	}
	if snapshot.LastError != "" {
		u.dashboard.progress.SetText(snapshot.LastError)
		return
	}
	mode := "plan-only"
	if snapshot.ApplyMode {
		mode = "apply enabled"
	}
	u.dashboard.progress.SetText("Ready. Mode: " + mode + ".")
}

func dashboardAudioSummary(snapshot StateSnapshot) string {
	if snapshot.AudioStatus == nil {
		return "Not scanned yet."
	}
	return fmt.Sprintf("%d tools checked, %d Bluetooth-like cards detected.", len(snapshot.AudioStatus.Tools), len(audio.BluetoothCards(snapshot.AudioStatus.Cards)))
}

func dashboardDoctorSummary(snapshot StateSnapshot) string {
	if snapshot.DoctorReport == nil {
		return "Not scanned yet."
	}
	return fmt.Sprintf("%s, RAM available %s.", fallback(snapshot.DoctorReport.System.OSName, "Linux system"), mb(snapshot.DoctorReport.Memory.MemAvailableKB))
}

func dashboardDisplaySummary(snapshot StateSnapshot) string {
	if snapshot.DisplayApps == nil {
		return "Not scanned yet."
	}
	return fmt.Sprintf("%d likely Electron/Chromium apps detected.", len(snapshot.DisplayApps))
}

func dashboardRecentDiagnostics(snapshot StateSnapshot) string {
	if snapshot.DoctorReport != nil && len(snapshot.DoctorReport.Warnings) > 0 {
		return formatWarnings(snapshot.DoctorReport.Warnings)
	}
	if snapshot.AudioStatus != nil {
		for _, tool := range snapshot.AudioStatus.Tools {
			if tool.Required && !tool.Found {
				return tool.Name + " is missing. Some audio checks may be limited."
			}
		}
	}
	if snapshot.DisplayApps != nil && displaySummary(snapshot.DisplayApps) == "Warning" {
		return "Some desktop launchers can be improved for Wayland preview mode."
	}
	return "No major warnings detected."
}
