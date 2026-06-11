package gui

import (
	"context"
	"time"

	"fyne.io/fyne/v2"
	fyneapp "fyne.io/fyne/v2/app"

	"github.com/dangnhatphi001/deskforge/internal/system"
)

func Run(ctx context.Context, runner system.CommandRunner, timeout time.Duration) error {
	if timeout <= 0 {
		timeout = 5 * time.Second
	}
	a := fyneapp.NewWithID("io.github.dangnhatphi001.deskforge")
	applyTheme(a, "System")

	window := a.NewWindow("DeskForge — Linux Desktop Repair Toolkit")
	window.Resize(fyne.NewSize(1280, 800))
	window.SetMaster()

	ui := newUI(ctx, a, window, runner, timeout)
	window.SetContent(ui.buildLayout())
	ui.showPage(0)
	ui.refreshAll()
	window.ShowAndRun()
	return nil
}
