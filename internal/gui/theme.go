package gui

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Modern color palette
var (
	colorPrimary    = color.NRGBA{R: 79, G: 70, B: 229, A: 255}
	colorPrimaryBg  = color.NRGBA{R: 79, G: 70, B: 229, A: 30}
	colorSuccess    = color.NRGBA{R: 16, G: 185, B: 129, A: 255}
	colorSuccessBg  = color.NRGBA{R: 16, G: 185, B: 129, A: 25}
	colorWarning    = color.NRGBA{R: 245, G: 158, B: 11, A: 255}
	colorWarningBg  = color.NRGBA{R: 245, G: 158, B: 11, A: 25}
	colorError      = color.NRGBA{R: 239, G: 68, B: 68, A: 255}
	colorErrorBg    = color.NRGBA{R: 239, G: 68, B: 68, A: 25}
	colorMuted      = color.NRGBA{R: 148, G: 163, B: 184, A: 255}
	colorSidebarBg  = color.NRGBA{R: 15, G: 23, B: 42, A: 255}
	colorSidebarAct = color.NRGBA{R: 30, G: 41, B: 59, A: 255}
)

func applyTheme(a fyne.App, mode string) {
	switch mode {
	case "Light":
		a.Settings().SetTheme(theme.LightTheme())
	case "Dark":
		a.Settings().SetTheme(theme.DarkTheme())
	default:
		a.Settings().SetTheme(theme.DefaultTheme())
	}
}

// Badge / Pill components

func badge(text string) fyne.CanvasObject {
	return pill(text, colorPrimary, colorPrimaryBg)
}

func statusBadge(text string) fyne.CanvasObject {
	switch strings.ToLower(text) {
	case "ok", "active", "found", "tracked", "apply enabled":
		return pill(text, colorSuccess, colorSuccessBg)
	case "warning", "missing", "inactive", "can improve":
		return pill(text, colorWarning, colorWarningBg)
	case "error":
		return pill(text, colorError, colorErrorBg)
	default:
		return pill(text, colorMuted, color.NRGBA{R: 241, G: 245, B: 249, A: 255})
	}
}

func pill(text string, fg, bg color.Color) fyne.CanvasObject {
	rect := canvas.NewRectangle(bg)
	rect.CornerRadius = 12
	label := widget.NewLabelWithStyle(text, fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	return container.NewStack(rect, container.NewPadded(label))
}

// Typography helpers

func muted(text string) *widget.Label {
	label := widget.NewLabel(text)
	return label
}

// mutedWrap creates a muted label that wraps at word boundaries — use only in wide containers.
func mutedWrap(text string) *widget.Label {
	label := widget.NewLabel(text)
	label.Wrapping = fyne.TextWrapWord
	return label
}

func heading(text string) fyne.CanvasObject {
	return widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
}

func subheading(text string) *widget.Label {
	label := widget.NewLabel(text)
	return label
}

// Page header with title and description

func pageHeader(title, description string) fyne.CanvasObject {
	return container.NewVBox(
		container.NewPadded(
			container.NewVBox(
				heading(title),
				subheading(description),
			),
		),
		widget.NewSeparator(),
	)
}

// Section card with rounded background

func sectionCard(title, subtitle string, content fyne.CanvasObject) fyne.CanvasObject {
	inner := container.NewVBox()
	if title != "" {
		header := widget.NewLabelWithStyle(title, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
		inner.Objects = append(inner.Objects, header)
	}
	if subtitle != "" {
		inner.Objects = append(inner.Objects, muted(subtitle))
	}
	inner.Objects = append(inner.Objects, widget.NewSeparator())
	inner.Objects = append(inner.Objects, content)

	return widget.NewCard("", "", inner)
}

// Toolbar with buttons and spacer

func toolbar(buttons ...fyne.CanvasObject) fyne.CanvasObject {
	items := append([]fyne.CanvasObject{}, buttons...)
	items = append(items, layout.NewSpacer())
	return container.NewHBox(items...)
}

// Button variants

func primaryButton(text string, tapped func()) fyne.CanvasObject {
	btn := widget.NewButton(text, tapped)
	btn.Importance = widget.HighImportance
	return btn
}

func dangerButton(text string, tapped func()) fyne.CanvasObject {
	btn := widget.NewButton(text, tapped)
	btn.Importance = widget.DangerImportance
	return btn
}

// Key-value display row

func keyValueRow(key, value, state string) fyne.CanvasObject {
	left := widget.NewLabelWithStyle(key, fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	valueLabel := widget.NewLabel(value)
	valueLabel.Truncation = fyne.TextTruncateEllipsis
	if state == "" {
		return container.NewBorder(nil, nil, left, nil, valueLabel)
	}
	return container.NewBorder(nil, nil, left, statusBadge(state), valueLabel)
}

func cardRows(rows ...fyne.CanvasObject) fyne.CanvasObject {
	items := make([]fyne.CanvasObject, 0, len(rows)*2)
	for i, row := range rows {
		if i > 0 {
			items = append(items, widget.NewSeparator())
		}
		items = append(items, row)
	}
	return container.NewVBox(items...)
}

// Sidebar navigation items with icons

type navItem struct {
	Icon string
	Text string
}

var navItems = []navItem{
	{"📊", "Dashboard"},
	{"🎵", "Audio"},
	{"🩺", "Doctor"},
	{"🖥", "Display"},
	{"📄", "Reports"},
	{"⚙️", "Settings"},
}
