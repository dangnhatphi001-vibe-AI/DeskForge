package gui

import (
	"bytes"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/dangnhatphi001/deskforge/internal/audio"
	"github.com/dangnhatphi001/deskforge/internal/display"
	"github.com/dangnhatphi001/deskforge/internal/doctor"
	"github.com/dangnhatphi001/deskforge/internal/report"
)

type reportsWidgets struct {
	text *widget.Entry
}

func (u *ui) buildReportsPage() fyne.CanvasObject {
	u.reports.text = widget.NewMultiLineEntry()
	u.reports.text.SetMinRowsVisible(22)
	u.reports.text.Wrapping = fyne.TextWrapWord
	u.reports.text.SetText("Generate a report from the current app state.")

	textReport := widget.NewButton("Generate Text Report", func() {
		u.reports.text.SetText(u.combinedTextReport())
	})
	jsonReport := widget.NewButton("Generate JSON Report", func() {
		value, err := u.combinedJSONReport()
		if err != nil {
			u.reports.text.SetText(err.Error())
			return
		}
		u.reports.text.SetText(value)
	})
	markdownReport := widget.NewButton("Generate Markdown Report", func() {
		u.reports.text.SetText(u.combinedMarkdownReport())
	})
	copyReport := widget.NewButton("Copy Report", func() {
		u.copyText(u.reports.text.Text)
	})

	page := container.NewVBox(
		pageHeader("Reports", "Generate selectable reports from the latest read-only scans."),
		toolbar(textReport, jsonReport, markdownReport, copyReport),
		sectionCard("Report output", "Text area is selectable and copyable", u.reports.text),
	)
	return container.NewVScroll(container.NewPadded(page))
}

func (u *ui) refreshReports() {
	if u.reports.text == nil {
		return
	}
}

type combinedReport struct {
	Audio   *audio.AudioStatus    `json:"audio,omitempty"`
	Doctor  *doctor.ScanReport    `json:"doctor,omitempty"`
	Display []display.ElectronApp `json:"display,omitempty"`
	Error   string                `json:"error,omitempty"`
	Safety  string                `json:"safety"`
}

func (u *ui) combinedReport() combinedReport {
	snapshot := u.state.Snapshot()
	mode := "plan-only"
	if snapshot.ApplyMode {
		mode = "apply enabled"
	}
	return combinedReport{
		Audio:   snapshot.AudioStatus,
		Doctor:  snapshot.DoctorReport,
		Display: snapshot.DisplayApps,
		Error:   snapshot.LastError,
		Safety:  mode,
	}
}

func (u *ui) combinedTextReport() string {
	snapshot := u.state.Snapshot()
	var b bytes.Buffer
	b.WriteString("DeskForge Report\n")
	mode := "plan-only"
	if snapshot.ApplyMode {
		mode = "apply enabled"
	}
	fmt.Fprintf(&b, "Safety: %s\n\n", mode)
	if snapshot.AudioStatus != nil {
		audio.PrintStatus(&b, *snapshot.AudioStatus)
		b.WriteString("\n\n")
	} else {
		b.WriteString("Audio: not scanned\n\n")
	}
	if snapshot.DoctorReport != nil {
		doctor.PrintScan(&b, *snapshot.DoctorReport)
		b.WriteString("\n\n")
	} else {
		b.WriteString("Doctor: not scanned\n\n")
	}
	if snapshot.DisplayApps != nil {
		display.PrintScan(&b, snapshot.DisplayApps)
	} else {
		b.WriteString("Display: not scanned\n")
	}
	if snapshot.LastError != "" {
		fmt.Fprintf(&b, "\n\nLast diagnostic note: %s\n", snapshot.LastError)
	}
	return b.String()
}

func (u *ui) combinedJSONReport() (string, error) {
	return report.JSON(u.combinedReport())
}

func (u *ui) combinedMarkdownReport() string {
	snapshot := u.state.Snapshot()
	mode := "plan-only"
	if snapshot.ApplyMode {
		mode = "apply enabled"
	}
	var b strings.Builder
	b.WriteString("# DeskForge Report\n\n")
	fmt.Fprintf(&b, "Safety: %s\n\n", mode)
	b.WriteString("## Dashboard\n\n")
	fmt.Fprintf(&b, "- Audio: %s\n", audioSummary(snapshot.AudioStatus))
	fmt.Fprintf(&b, "- Doctor: %s\n", doctorSummary(snapshot.DoctorReport))
	fmt.Fprintf(&b, "- Display: %s\n\n", displaySummary(snapshot.DisplayApps))
	if snapshot.DoctorReport != nil {
		b.WriteString("## System\n\n")
		fmt.Fprintf(&b, "- OS: %s\n", fallback(snapshot.DoctorReport.System.OSName, "unknown"))
		fmt.Fprintf(&b, "- Kernel: %s\n", fallback(snapshot.DoctorReport.System.Kernel, "unknown"))
		fmt.Fprintf(&b, "- Session: %s\n", fallback(snapshot.DoctorReport.Desktop.SessionType, "unknown"))
		fmt.Fprintf(&b, "- Desktop: %s\n\n", fallback(snapshot.DoctorReport.Desktop.Desktop, "unknown"))
	}
	if snapshot.AudioStatus != nil {
		b.WriteString("## Audio\n\n")
		for _, tool := range snapshot.AudioStatus.Tools {
			fmt.Fprintf(&b, "- %s: %s\n", tool.Name, mapBool(tool.Found, "found", "missing"))
		}
		b.WriteString("\n")
	}
	if snapshot.DisplayApps != nil {
		b.WriteString("## Display\n\n")
		for _, app := range snapshot.DisplayApps {
			fmt.Fprintf(&b, "- %s: %s\n", displayName(app), app.Status)
		}
		b.WriteString("\n")
	}
	if snapshot.LastError != "" {
		fmt.Fprintf(&b, "## Diagnostic Note\n\n%s\n", snapshot.LastError)
	}
	return b.String()
}

func mapBool(value bool, yes string, no string) string {
	if value {
		return yes
	}
	return no
}
