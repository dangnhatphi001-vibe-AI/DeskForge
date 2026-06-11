package gui

import (
	"context"
	"fmt"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/dangnhatphi001/deskforge/internal/display"
)

type displayWidgets struct {
	list        *widget.List
	selectedRow int
	status      *widget.Label
	details     *widget.Label
}

func (u *ui) buildDisplayPage() fyne.CanvasObject {
	u.display.selectedRow = -1
	u.display.status = muted("No scan yet.")
	u.display.details = muted("Select an app to preview its current and planned Exec lines.")
	u.display.list = widget.NewList(
		func() int {
			return len(u.state.Snapshot().DisplayApps)
		},
		func() fyne.CanvasObject {
			name := widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
			detail := muted("")
			return container.NewVBox(name, detail)
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			apps := u.state.Snapshot().DisplayApps
			box := obj.(*fyne.Container)
			name := box.Objects[0].(*widget.Label)
			detail := box.Objects[1].(*widget.Label)
			if id < 0 || id >= len(apps) {
				name.SetText("")
				detail.SetText("")
				return
			}
			app := apps[id]
			name.SetText(displayName(app))
			detail.SetText(fmt.Sprintf("%s | %s", app.Status, app.Entry.Path))
		},
	)
	u.display.list.OnSelected = func(id widget.ListItemID) {
		u.display.selectedRow = id
		u.refreshDisplayDetails()
	}

	// Scan actions
	scanSection := container.NewHBox(
		primaryButton("🔍  Scan Apps", func() {
			u.runTask("Scanning desktop applications...", func(ctx context.Context) error {
				apps, err := display.NewScanner().Scan()
				u.state.SetDisplayApps(apps, err)
				return nil
			}, func() {
				u.display.list.Refresh()
				u.refreshDisplayDetails()
			})
		}),
		widget.NewButton("👁  Preview Wayland Patch", func() {
			u.previewDisplayPlan("fix")
		}),
		widget.NewButton("↩️  Preview Restore", func() {
			u.previewDisplayPlan("restore")
		}),
	)

	// Apply actions
	applySection := container.NewHBox(
		dangerButton("🔧  Apply Patch", func() {
			if !u.state.Snapshot().ApplyMode {
				u.showTextDialog("Apply Mode Disabled", "Enable Apply Mode in Settings.")
				return
			}
			snapshot := u.state.Snapshot()
			if len(snapshot.DisplayApps) == 0 {
				u.showTextDialog("Apply Patch", "Run Scan Apps first.")
				return
			}
			idx := u.display.selectedRow
			if idx < 0 || idx >= len(snapshot.DisplayApps) {
				idx = 0
			}
			query := displayName(snapshot.DisplayApps[idx])
			plan, err := display.BuildFixPlan(snapshot.DisplayApps, query)
			if err != nil {
				u.showTextDialog("Apply Patch", err.Error())
				return
			}
			u.showConfirmDialog("Apply Wayland Patch?",
				fmt.Sprintf("This will patch %s with Wayland flags.\nA backup will be created.", plan.AppName),
				func() {
					u.runTask("Applying Wayland patch...", func(ctx context.Context) error {
						return display.ApplyFix(plan)
					}, func() {
						u.runTask("Rescanning...", func(ctx context.Context) error {
							apps, err := display.NewScanner().Scan()
							u.state.SetDisplayApps(apps, err)
							return nil
						}, func() {
							u.display.list.Refresh()
							u.refreshDisplayDetails()
						})
					})
				})
		}),
		dangerButton("↩️  Restore Backup", func() {
			if !u.state.Snapshot().ApplyMode {
				u.showTextDialog("Apply Mode Disabled", "Enable Apply Mode in Settings.")
				return
			}
			snapshot := u.state.Snapshot()
			if len(snapshot.DisplayApps) == 0 {
				u.showTextDialog("Restore Backup", "Run Scan Apps first.")
				return
			}
			idx := u.display.selectedRow
			if idx < 0 || idx >= len(snapshot.DisplayApps) {
				idx = 0
			}
			query := displayName(snapshot.DisplayApps[idx])
			plan, err := display.BuildRestorePlan(snapshot.DisplayApps, query)
			if err != nil {
				u.showTextDialog("Restore Backup", err.Error())
				return
			}
			u.showConfirmDialog("Restore Backup?",
				fmt.Sprintf("This will restore %s from backup.", plan.AppName),
				func() {
					u.runTask("Restoring from backup...", func(ctx context.Context) error {
						return display.ApplyRestore(plan)
					}, func() {
						u.runTask("Rescanning...", func(ctx context.Context) error {
							apps, err := display.NewScanner().Scan()
							u.state.SetDisplayApps(apps, err)
							return nil
						}, func() {
							u.display.list.Refresh()
							u.refreshDisplayDetails()
						})
					})
				})
		}),
	)

	left := sectionCard("📱  Detected Apps", "Name, status, and desktop file path",
		container.NewBorder(u.display.status, nil, nil, nil, u.display.list))
	right := sectionCard("📝  App Detail", "Current and planned launcher command", u.display.details)
	split := container.NewHSplit(left, right)
	split.Offset = 0.45

	page := container.NewBorder(
		container.NewVBox(
			pageHeader("🖥  Display", "Electron and Chromium desktop app display diagnostics"),
			scanSection,
			widget.NewSeparator(),
			container.NewVBox(
				widget.NewLabelWithStyle("Actions (requires Apply Mode)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
				applySection,
			),
			widget.NewSeparator(),
		),
		nil, nil, nil,
		split,
	)
	return container.NewPadded(page)
}

func (u *ui) refreshDisplay() {
	if u.display.list == nil {
		return
	}
	snapshot := u.state.Snapshot()
	u.display.status.SetText(fmt.Sprintf("Detected apps: %d | Overall: %s", len(snapshot.DisplayApps), displaySummary(snapshot.DisplayApps)))
	u.display.list.Refresh()
	u.refreshDisplayDetails()
}

func (u *ui) refreshDisplayDetails() {
	if u.display.details == nil {
		return
	}
	apps := u.state.Snapshot().DisplayApps
	idx := u.display.selectedRow
	if len(apps) == 0 {
		u.display.details.SetText("No apps scanned yet. Click Scan Apps.")
		return
	}
	if idx < 0 || idx >= len(apps) {
		idx = 0
	}
	app := apps[idx]
	planned := display.PatchExecForWayland(app.Entry.Exec)
	u.display.details.SetText(fmt.Sprintf(
		"Name: %s\nStatus: %s\nDesktop file: %s\n\nCurrent Exec:\n%s\n\nPlanned patched Exec:\n%s",
		displayName(app),
		app.Status,
		app.Entry.Path,
		app.Entry.Exec,
		planned,
	))
}

func (u *ui) previewDisplayPlan(action string) {
	snapshot := u.state.Snapshot()
	if len(snapshot.DisplayApps) == 0 {
		u.showTextDialog("Display Plan", "Run Scan Apps first.")
		return
	}
	idx := u.display.selectedRow
	if idx < 0 || idx >= len(snapshot.DisplayApps) {
		idx = 0
	}
	query := displayName(snapshot.DisplayApps[idx])
	var plan display.DisplayPlan
	var err error
	if action == "fix" {
		plan, err = display.BuildFixPlan(snapshot.DisplayApps, query)
	} else {
		plan, err = display.BuildRestorePlan(snapshot.DisplayApps, query)
	}
	if err != nil {
		u.showTextDialog("Display Plan", err.Error())
		return
	}
	u.showTextDialog("Display "+action+" plan", planTextDisplay("Display "+action+" plan", plan))
}

func displayName(app display.ElectronApp) string {
	if app.Entry.Name != "" {
		return app.Entry.Name
	}
	return filepath.Base(app.Entry.Path)
}
