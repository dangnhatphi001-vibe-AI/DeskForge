package gui

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type settingsWidgets struct {
	status *widget.Label
}

func (u *ui) buildSettingsPage() fyne.CanvasObject {
	u.settings.status = muted("")
	verbose := widget.NewCheck("Verbose diagnostics", func(value bool) {
		u.state.SetVerbose(value)
		u.refreshSettings()
	})
	applyMode := widget.NewCheck("Apply Mode (enables action execution)", func(value bool) {
		u.state.SetApplyMode(value)
		u.refreshSettings()
		u.refreshStatus()
	})
	themeSelect := widget.NewSelect([]string{"System", "Light", "Dark"}, func(value string) {
		applyTheme(u.app, value)
	})
	themeSelect.SetSelected("System")

	page := container.NewVBox(
		pageHeader("⚙️  Settings", "Session-only GUI settings"),
		container.NewGridWithColumns(2,
			sectionCard("🛡️  Safety Mode", "Control action execution", container.NewVBox(
				applyMode,
				muted("When disabled: plan-only mode.\nWhen enabled: actions execute with confirmation."),
			)),
			sectionCard("🎨  Theme", "System, light, or dark", themeSelect),
		),
		container.NewGridWithColumns(2,
			sectionCard("🔧  Diagnostics", "Timeout and verbosity", container.NewVBox(
				muted(fmt.Sprintf("Command timeout: %s", u.timeout)),
				verbose,
			)),
			sectionCard("📊  Status", "", u.settings.status),
		),
	)
	return container.NewVScroll(container.NewPadded(page))
}

func (u *ui) refreshSettings() {
	if u.settings.status == nil {
		return
	}
	snapshot := u.state.Snapshot()
	u.settings.status.SetText(fmt.Sprintf("Verbose diagnostics: %s", formatBool(snapshot.Verbose)))
}
