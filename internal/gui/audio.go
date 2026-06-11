package gui

import (
	"context"
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"github.com/dangnhatphi001/deskforge/internal/audio"
	"github.com/dangnhatphi001/deskforge/internal/diag"
)

type audioWidgets struct {
	tools          *widget.Label
	services       *widget.Label
	cards          *widget.Label
	recommendation *widget.Label
}

func (u *ui) buildAudioPage() fyne.CanvasObject {
	u.audio.tools = muted("No scan yet.")
	u.audio.services = muted("No scan yet.")
	u.audio.cards = muted("No Bluetooth audio cards detected yet.")
	u.audio.recommendation = muted("Run audio status to inspect available profiles.")

	// Scan actions
	scanSection := container.NewHBox(
		primaryButton("🔄  Refresh Status", func() {
			u.runTask("Refreshing audio status...", func(ctx context.Context) error {
				status, err := audio.NewService(u.runner).Status(ctx)
				u.state.SetAudioStatus(status, err)
				return nil
			}, nil)
		}),
		widget.NewButton("📋  Show Call Plan", func() {
			u.runTask("Building call mode plan...", func(ctx context.Context) error {
				svc := audio.NewService(u.runner)
				status, _ := svc.Status(ctx)
				plan, err := svc.PlanProfileMode(ctx, "call")
				if err != nil {
					return err
				}
				fyne.Do(func() { u.showTextDialog("Audio Call Mode Plan", planTextAudioProfile(status, plan)) })
				return nil
			}, nil)
		}),
		widget.NewButton("🎵  Show Music Plan", func() {
			u.runTask("Building music mode plan...", func(ctx context.Context) error {
				svc := audio.NewService(u.runner)
				status, _ := svc.Status(ctx)
				plan, err := svc.PlanProfileMode(ctx, "music")
				if err != nil {
					return err
				}
				fyne.Do(func() { u.showTextDialog("Audio Music Mode Plan", planTextAudioProfile(status, plan)) })
				return nil
			}, nil)
		}),
		widget.NewButton("🔧  Show Repair Plan", func() {
			u.runTask("Building repair plan...", func(ctx context.Context) error {
				svc := audio.NewService(u.runner)
				status, _ := svc.Status(ctx)
				plan := audio.PlanRepair()
				fyne.Do(func() { u.showTextDialog("Audio Repair Plan", planTextAudioRepair(status, plan)) })
				return nil
			}, nil)
		}),
	)

	// Apply actions
	applySection := container.NewHBox(
		dangerButton("🎵  Switch to Music", func() {
			if !u.state.Snapshot().ApplyMode {
				u.showTextDialog("Apply Mode Disabled", "Enable Apply Mode in Settings to execute actions.")
				return
			}
			u.showConfirmDialog("Switch to Music Mode?",
				"This will switch your Bluetooth audio profile to A2DP (music) mode.",
				func() {
					u.runTask("Switching to music mode...", func(ctx context.Context) error {
						svc := audio.NewService(u.runner)
						status, _ := svc.Status(ctx)
						_, profile, ok := audio.SelectProfile(status.Cards, "music")
						if !ok {
							return fmt.Errorf("no music profile available")
						}
						card := audio.BluetoothCards(status.Cards)
						if len(card) == 0 {
							return fmt.Errorf("no Bluetooth card found")
						}
						return svc.ExecuteProfileSwitch(ctx, card[0].Name, profile.Name)
					}, func() {
						u.runTask("Refreshing...", func(ctx context.Context) error {
							status, err := audio.NewService(u.runner).Status(ctx)
							u.state.SetAudioStatus(status, err)
							return nil
						}, nil)
					})
				})
		}),
		dangerButton("📞  Switch to Call", func() {
			if !u.state.Snapshot().ApplyMode {
				u.showTextDialog("Apply Mode Disabled", "Enable Apply Mode in Settings.")
				return
			}
			u.showConfirmDialog("Switch to Call Mode?",
				"This will switch your Bluetooth audio profile to HFP/HSP (call) mode.",
				func() {
					u.runTask("Switching to call mode...", func(ctx context.Context) error {
						svc := audio.NewService(u.runner)
						status, _ := svc.Status(ctx)
						_, profile, ok := audio.SelectProfile(status.Cards, "call")
						if !ok {
							return fmt.Errorf("no call profile available")
						}
						card := audio.BluetoothCards(status.Cards)
						if len(card) == 0 {
							return fmt.Errorf("no Bluetooth card found")
						}
						return svc.ExecuteProfileSwitch(ctx, card[0].Name, profile.Name)
					}, func() {
						u.runTask("Refreshing...", func(ctx context.Context) error {
							status, err := audio.NewService(u.runner).Status(ctx)
							u.state.SetAudioStatus(status, err)
							return nil
						}, nil)
					})
				})
		}),
		dangerButton("🔊  Restart Audio Stack", func() {
			if !u.state.Snapshot().ApplyMode {
				u.showTextDialog("Apply Mode Disabled", "Enable Apply Mode in Settings.")
				return
			}
			u.showConfirmDialog("Restart Audio Stack?",
				"This will restart PipeWire and WirePlumber. Audio may briefly disconnect.",
				func() {
					u.runTask("Restarting audio services...", func(ctx context.Context) error {
						svc := audio.NewService(u.runner)
						if err := svc.ExecuteServiceRestart(ctx, "pipewire", false); err != nil {
							return err
						}
						return svc.ExecuteServiceRestart(ctx, "wireplumber", false)
					}, func() {
						u.runTask("Refreshing...", func(ctx context.Context) error {
							status, err := audio.NewService(u.runner).Status(ctx)
							u.state.SetAudioStatus(status, err)
							return nil
						}, nil)
					})
				})
		}),
	)

	page := container.NewVBox(
		pageHeader("🎵  Audio", "Bluetooth headset profile and PipeWire/WirePlumber diagnostics"),
		scanSection,
		widget.NewSeparator(),
		container.NewVBox(
			widget.NewLabelWithStyle("Actions (requires Apply Mode)", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}),
			applySection,
		),
		widget.NewSeparator(),
		container.NewGridWithColumns(2,
			sectionCard("🔧  Tools", "wpctl, pactl, bluetoothctl", u.audio.tools),
			sectionCard("⚙️  Services", "PipeWire, WirePlumber, Bluetooth", u.audio.services),
		),
		sectionCard("🎧  Bluetooth Devices", "Detected Bluetooth audio cards", u.audio.cards),
		sectionCard("💡  Recommendation", "Music, call, and microphone usability", u.audio.recommendation),
	)
	return container.NewVScroll(container.NewPadded(page))
}

func (u *ui) refreshAudio() {
	snapshot := u.state.Snapshot()
	if u.audio.tools == nil {
		return
	}
	if snapshot.AudioStatus == nil {
		u.audio.tools.SetText("No scan yet.")
		u.audio.services.SetText("No scan yet.")
		u.audio.cards.SetText("No Bluetooth audio cards detected yet.")
		u.audio.recommendation.SetText("Run audio status to inspect available profiles.")
		return
	}
	status := snapshot.AudioStatus
	u.audio.tools.SetText(formatAudioTools(status.Tools))
	u.audio.services.SetText(formatAudioServices(status.Services))
	u.audio.cards.SetText(formatAudioCards(status.Cards))
	u.audio.recommendation.SetText(formatAudioRecommendation(status.Cards))
}

func formatAudioTools(tools []audio.ToolStatus) string {
	if len(tools) == 0 {
		return "No tool checks available."
	}
	var lines []string
	for _, tool := range tools {
		state := "Missing"
		if tool.Found {
			state = "OK"
		}
		line := fmt.Sprintf("%s: %s", tool.Name, state)
		if tool.Path != "" {
			line += " (" + tool.Path + ")"
		}
		if tool.Required && !tool.Found {
			line += " - required for card/profile inspection"
		}
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func formatAudioServices(checks []diag.CheckResult) string {
	if len(checks) == 0 {
		return "No service checks available."
	}
	var lines []string
	for _, check := range checks {
		state := "Unknown"
		switch check.Severity {
		case diag.SeverityOK:
			state = "Active"
		case diag.SeverityWarning:
			state = "Inactive"
		case diag.SeverityError:
			state = "Error"
		}
		lines = append(lines, fmt.Sprintf("%s: %s - %s", check.Title, state, check.Message))
	}
	return strings.Join(lines, "\n")
}

func formatAudioCards(cards []audio.AudioCard) string {
	var b strings.Builder
	count := 0
	for _, card := range cards {
		if !card.BluetoothLike {
			continue
		}
		count++
		name := card.Description
		if name == "" {
			name = card.Name
		}
		fmt.Fprintf(&b, "%s\n", name)
		fmt.Fprintf(&b, "  card: %s\n", card.Name)
		if card.ActiveProfile != "" {
			fmt.Fprintf(&b, "  current profile: %s\n", card.ActiveProfile)
		}
		for _, profile := range card.Profiles {
			state := "available"
			if !profile.Available {
				state = "unavailable"
			}
			fmt.Fprintf(&b, "  - %s (%s)\n", profile.Name, state)
		}
	}
	if count == 0 {
		return "No Bluetooth audio cards detected from current pactl output."
	}
	return strings.TrimSpace(b.String())
}

func formatAudioRecommendation(cards []audio.AudioCard) string {
	_, music, hasMusic := audio.SelectProfile(cards, "music")
	_, call, hasCall := audio.SelectProfile(cards, "call")
	var lines []string
	if hasMusic {
		lines = append(lines, "Music mode: "+music.Name)
	} else {
		lines = append(lines, "Music mode: no available A2DP profile detected.")
	}
	if hasCall {
		lines = append(lines, "Call mode: "+call.Name)
		lines = append(lines, "Mic usability: likely available through call profile.")
	} else {
		lines = append(lines, "Call mode: no available HFP/HSP profile detected.")
		lines = append(lines, "Mic usability: unknown until a call-capable profile is detected.")
	}
	return strings.Join(lines, "\n")
}
