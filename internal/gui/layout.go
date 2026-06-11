package gui

import (
	"bytes"
	"context"
	"fmt"
	"image/color"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	coreapp "github.com/dangnhatphi001/deskforge/internal/app"
	"github.com/dangnhatphi001/deskforge/internal/audio"
	"github.com/dangnhatphi001/deskforge/internal/diag"
	"github.com/dangnhatphi001/deskforge/internal/display"
	"github.com/dangnhatphi001/deskforge/internal/doctor"
	"github.com/dangnhatphi001/deskforge/internal/system"
)

type ui struct {
	ctx     context.Context
	app     fyne.App
	window  fyne.Window
	runner  system.CommandRunner
	timeout time.Duration
	state   *AppState

	pages       []fyne.CanvasObject
	content     *fyne.Container
	nav         *widget.List
	statusLabel *widget.Label

	dashboard dashboardWidgets
	audio     audioWidgets
	doctor    doctorWidgets
	display   displayWidgets
	reports   reportsWidgets
	settings  settingsWidgets
}

func newUI(ctx context.Context, app fyne.App, window fyne.Window, runner system.CommandRunner, timeout time.Duration) *ui {
	return &ui{
		ctx:     ctx,
		app:     app,
		window:  window,
		runner:  runner,
		timeout: timeout,
		state:   NewState(timeout),
	}
}

func (u *ui) buildLayout() fyne.CanvasObject {
	// Build sidebar with icon-labeled nav items
	navLabels := make([]string, len(navItems))
	for i, item := range navItems {
		navLabels[i] = item.Icon + "  " + item.Text
	}
	u.nav = widget.NewList(
		func() int { return len(navLabels) },
		func() fyne.CanvasObject {
			label := widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{})
			return container.NewPadded(label)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			label := obj.(*fyne.Container).Objects[0].(*widget.Label)
			label.SetText(navLabels[id])
		},
	)
	u.nav.OnSelected = func(id widget.ListItemID) {
		u.showPage(int(id))
	}

	u.statusLabel = widget.NewLabel("Ready")
	u.content = container.NewMax()
	u.pages = []fyne.CanvasObject{
		u.buildDashboardPage(),
		u.buildAudioPage(),
		u.buildDoctorPage(),
		u.buildDisplayPage(),
		u.buildReportsPage(),
		u.buildSettingsPage(),
	}

	// Modern sidebar with dark background — fixed width
	sidebarBg := canvas.NewRectangle(colorSidebarBg)
	sidebarHeader := container.NewPadded(
		container.NewVBox(
			canvas.NewText("  DeskForge", color.NRGBA{R: 255, G: 255, B: 255, A: 255}),
			canvas.NewText("  Desktop Repair", colorMuted),
		),
	)
	sidebarContent := container.NewBorder(
		container.NewVBox(sidebarHeader, widget.NewSeparator()),
		container.NewPadded(badge("v"+coreapp.Version)),
		nil, nil,
		u.nav,
	)
	sidebar := container.NewMax(sidebarBg, sidebarContent)
	sidebarWithWidth := container.New(&fixedWidthLayout{width: 250}, sidebar)

	// Top bar
	topBar := container.NewHBox(
		widget.NewLabelWithStyle("DeskForge", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
		badge("v"+coreapp.Version),
		statusBadge("Safe"),
	)

	// Status bar at bottom
	statusBar := container.NewHBox(
		badge("Safe by default"),
		u.statusLabel,
	)

	// Main layout: sidebar left, content right
	mainContent := container.NewBorder(
		container.NewPadded(topBar),
		container.NewPadded(statusBar),
		nil, nil,
		u.content,
	)
	return container.NewBorder(nil, nil, sidebarWithWidth, nil, mainContent)
}

// fixedWidthLayout forces a fixed width for its child.
type fixedWidthLayout struct {
	width float32
}

func (l *fixedWidthLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, obj := range objects {
		obj.Resize(fyne.NewSize(l.width, size.Height))
		obj.Move(fyne.NewPos(0, 0))
	}
}

func (l *fixedWidthLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(l.width, 0)
}

func (u *ui) showPage(index int) {
	if index < 0 || index >= len(u.pages) {
		return
	}
	u.content.Objects = []fyne.CanvasObject{u.pages[index]}
	u.content.Refresh()
	if u.nav != nil {
		u.nav.Select(widget.ListItemID(index))
	}
}

func (u *ui) refreshAll() {
	u.refreshDashboard()
	u.refreshAudio()
	u.refreshDoctor()
	u.refreshDisplay()
	u.refreshReports()
	u.refreshSettings()
	u.refreshStatus()
}

func (u *ui) refreshStatus() {
	snapshot := u.state.Snapshot()
	mode := "plan-only"
	if snapshot.ApplyMode {
		mode = "apply enabled"
	}
	switch {
	case snapshot.Busy:
		u.statusLabel.SetText(snapshot.LastError + " | " + mode)
	case snapshot.LastError != "":
		u.statusLabel.SetText("Note: " + snapshot.LastError + " | " + mode)
	case !snapshot.LastScan.IsZero():
		u.statusLabel.SetText("Last scan: " + snapshot.LastScan.Format("15:04:05") + " | " + mode)
	default:
		u.statusLabel.SetText(mode + " | no scans yet")
	}
}

func (u *ui) runTask(message string, task func(context.Context) error, after func()) {
	u.state.SetBusy(message)
	fyne.Do(func() {
		u.refreshAll()
	})
	go func() {
		ctx, cancel := context.WithTimeout(u.ctx, u.timeout)
		defer cancel()
		err := task(ctx)
		fyne.Do(func() {
			if err != nil {
				u.state.SetError(err.Error())
			} else {
				u.state.FinishBusy()
			}
			if after != nil {
				after()
			}
			u.refreshAll()
		})
	}()
}

func (u *ui) runFullScan() {
	u.state.SetBusy("Running full scan...")
	fyne.Do(func() {
		u.refreshAll()
	})
	go func() {
		ctx, cancel := context.WithTimeout(u.ctx, u.timeout)
		defer cancel()

		var errParts []string
		audioStatus, err := audio.NewService(u.runner).Status(ctx)
		if err != nil {
			errParts = append(errParts, "audio: "+err.Error())
		}
		doctorReport, err := doctor.NewScanner(u.runner).Scan(ctx)
		if err != nil {
			errParts = append(errParts, "doctor: "+err.Error())
		}
		apps, err := display.NewScanner().Scan()
		if err != nil {
			errParts = append(errParts, "display: "+err.Error())
		}

		fyne.Do(func() {
			u.state.SetFullScan(audioStatus, doctorReport, apps, strings.Join(errParts, "; "))
			u.refreshAll()
		})
	}()
}

func (u *ui) showTextDialog(title string, text string) {
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapBreak

	scroll := container.NewScroll(label)
	scroll.SetMinSize(fyne.NewSize(900, 520))

	d := dialog.NewCustom(title, "Close", scroll, u.window)
	d.Resize(fyne.NewSize(900, 520))
	d.Show()
}

func (u *ui) showConfirmDialog(title, message string, onConfirm func()) {
	dialog.ShowConfirm(title, message, func(ok bool) {
		if ok && onConfirm != nil {
			onConfirm()
		}
	}, u.window)
}

func (u *ui) copyText(text string) {
	u.app.Clipboard().SetContent(text)
	u.state.SetError("Copied report to clipboard.")
	u.refreshStatus()
}

func planTextAudioProfile(status audio.AudioStatus, plan audio.ProfilePlan) string {
	return audio.FormatProfilePlan(status, plan)
}

func planTextAudioRepair(status audio.AudioStatus, plan audio.RepairPlan) string {
	return audio.FormatRepairPlan(status, plan)
}

func planTextDoctor(plan doctor.SafeFixPlan) string {
	var b bytes.Buffer
	doctor.PrintSafeFixPlan(&b, plan)
	return b.String()
}

func planTextDisplay(title string, plan display.DisplayPlan) string {
	return display.FormatDisplayPlan(title, plan)
}

func formatBool(value bool) string {
	if value {
		return "yes"
	}
	return "no"
}

func mb(kb uint64) string {
	return fmt.Sprintf("%d MB", kb/1024)
}

func formatServiceChecks(checks []diag.CheckResult) string {
	if len(checks) == 0 {
		return "No service checks available."
	}
	var b strings.Builder
	for _, check := range checks {
		fmt.Fprintf(&b, "%s: %s - %s\n", check.Title, check.Severity, check.Message)
	}
	return strings.TrimSpace(b.String())
}

func formatWarnings(checks []diag.CheckResult) string {
	if len(checks) == 0 {
		return "No major warnings detected."
	}
	var b strings.Builder
	for _, check := range checks {
		fmt.Fprintf(&b, "%s: %s\n", check.Title, check.Message)
	}
	return strings.TrimSpace(b.String())
}

func lastScanText(snapshot StateSnapshot) string {
	if snapshot.LastScan.IsZero() {
		return "Last scan: not run yet"
	}
	return "Last scan: " + snapshot.LastScan.Format("2006-01-02 15:04:05")
}
