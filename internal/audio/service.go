package audio

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"

	"github.com/dangnhatphi001/deskforge/internal/diag"
	"github.com/dangnhatphi001/deskforge/internal/system"
)

type Service struct {
	Runner system.CommandRunner
}

func NewService(runner system.CommandRunner) Service {
	return Service{Runner: runner}
}

func (s Service) Status(ctx context.Context) (AudioStatus, error) {
	status := AudioStatus{}
	status.Tools = []ToolStatus{
		s.tool("wpctl", false, "PipeWire object status"),
		s.tool("pactl", true, "PulseAudio/PipeWire card profile inspection"),
		s.tool("bluetoothctl", false, "Bluetooth controller inspection"),
	}

	// Run service checks in parallel
	var wg sync.WaitGroup
	var mu sync.Mutex
	services := make([]diag.CheckResult, 3)
	serviceNames := []struct {
		scope  string
		name   string
		isUser bool
	}{
		{"user", "pipewire", true},
		{"user", "wireplumber", true},
		{"system", "bluetooth", false},
	}
	for i, svc := range serviceNames {
		wg.Add(1)
		go func(i int, scope, name string, isUser bool) {
			defer wg.Done()
			var result diag.CheckResult
			if isUser {
				result = system.IsUserServiceActive(ctx, s.Runner, name)
			} else {
				result = system.IsSystemServiceActive(ctx, s.Runner, name)
			}
			mu.Lock()
			services[i] = result
			mu.Unlock()
		}(i, svc.scope, svc.name, svc.isUser)
	}

	// Run wpctl and pactl in parallel too
	var wpctlStatus string
	var wpctlChecks []diag.CheckResult
	var cards []AudioCard
	var pactlChecks []diag.CheckResult

	if toolFound(status.Tools, "wpctl") {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := s.Runner.Run(ctx, "wpctl", "status")
			mu.Lock()
			if err == nil {
				wpctlStatus = strings.TrimSpace(result.Stdout)
			} else {
				wpctlChecks = append(wpctlChecks, diag.CheckResult{
					ID:       "audio_wpctl_status",
					Title:    "wpctl status",
					Severity: diag.SeverityWarning,
					Message:  "wpctl status could not be read",
					Details:  []string{strings.TrimSpace(result.Stderr)},
				})
			}
			mu.Unlock()
		}()
	}

	if toolFound(status.Tools, "pactl") {
		wg.Add(1)
		go func() {
			defer wg.Done()
			result, err := s.Runner.Run(ctx, "pactl", "list", "cards")
			mu.Lock()
			if err == nil {
				cards = ParsePactlCards(result.Stdout)
			} else {
				pactlChecks = append(pactlChecks, diag.CheckResult{
					ID:       "audio_pactl_cards",
					Title:    "pactl cards",
					Severity: diag.SeverityWarning,
					Message:  "pactl list cards failed",
					Details:  []string{strings.TrimSpace(result.Stderr)},
					Suggestions: []string{
						"Check whether PipeWire/PulseAudio is running for this user session.",
					},
				})
			}
			mu.Unlock()
		}()
	}

	wg.Wait()

	status.Services = services
	status.WPCTLStatus = wpctlStatus
	status.Cards = cards
	status.Checks = append(status.Checks, wpctlChecks...)
	status.Checks = append(status.Checks, pactlChecks...)

	return status, nil
}

func (s Service) tool(name string, required bool, usedFor string) ToolStatus {
	path, err := s.Runner.LookPath(name)
	if err != nil {
		return ToolStatus{Name: name, Required: required, UsedFor: usedFor, ErrorText: err.Error()}
	}
	return ToolStatus{Name: name, Found: true, Path: path, Required: required, UsedFor: usedFor}
}

func toolFound(tools []ToolStatus, name string) bool {
	for _, tool := range tools {
		if tool.Name == name {
			return tool.Found
		}
	}
	return false
}

func PrintStatus(w io.Writer, status AudioStatus) {
	fmt.Fprintln(w, "Audio status")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Tools:")
	for _, tool := range status.Tools {
		state := "missing"
		if tool.Found {
			state = "found"
		}
		fmt.Fprintf(w, "  - %s: %s", tool.Name, state)
		if tool.Path != "" {
			fmt.Fprintf(w, " (%s)", tool.Path)
		}
		fmt.Fprintln(w)
	}

	fmt.Fprintln(w)
	fmt.Fprintln(w, "Services:")
	for _, check := range status.Services {
		fmt.Fprintf(w, "  - %s: %s - %s\n", check.Title, check.Severity, check.Message)
	}

	fmt.Fprintln(w)
	fmt.Fprintln(w, "Bluetooth audio cards:")
	count := 0
	for _, card := range status.Cards {
		if !card.BluetoothLike {
			continue
		}
		count++
		name := card.Description
		if name == "" {
			name = card.Name
		}
		fmt.Fprintf(w, "  - %s\n", name)
		fmt.Fprintf(w, "    card: %s\n", card.Name)
		if card.ActiveProfile != "" {
			fmt.Fprintf(w, "    active profile: %s\n", card.ActiveProfile)
		}
		if len(card.Profiles) > 0 {
			fmt.Fprintln(w, "    profiles:")
			for _, profile := range card.Profiles {
				state := "available"
				if !profile.Available {
					state = "unavailable"
				}
				fmt.Fprintf(w, "      - %s (%s)\n", profile.Name, state)
			}
		}
	}
	if count == 0 {
		fmt.Fprintln(w, "  No Bluetooth audio cards detected from pactl output.")
	}

	fmt.Fprintln(w)
	fmt.Fprintln(w, "Recommendation:")
	fmt.Fprintln(w, "  - Music mode: use an A2DP profile.")
	fmt.Fprintln(w, "  - Call mode: use an HFP/HSP/handsfree/headset profile.")
}

func PrintProfilePlan(w io.Writer, plan ProfilePlan) {
	fmt.Fprintf(w, "Audio %s plan\n\n", plan.Mode)
	fmt.Fprintln(w, plan.Message)
	if plan.CardName != "" {
		fmt.Fprintf(w, "Card: %s\n", plan.CardName)
	}
	if plan.ProfileName != "" {
		fmt.Fprintf(w, "Profile: %s\n", plan.ProfileName)
	}
	printCommands(w, plan.Commands)
	for _, suggestion := range plan.Suggestions {
		fmt.Fprintf(w, "- %s\n", suggestion)
	}
}

func PrintRepairPlan(w io.Writer, plan RepairPlan) {
	fmt.Fprintln(w, "Audio repair plan")
	fmt.Fprintln(w)
	fmt.Fprintln(w, plan.Message)
	printCommands(w, plan.Commands)
}

// FormatProfilePlan generates a detailed, readable audio profile switch plan.
func FormatProfilePlan(status AudioStatus, plan ProfilePlan) string {
	var b strings.Builder

	b.WriteString("═══════════════════════════════════════\n")
	b.WriteString("       AUDIO PROFILE SWITCH PLAN\n")
	b.WriteString("═══════════════════════════════════════\n\n")

	b.WriteString(fmt.Sprintf("Mode: %s\n\n", plan.Mode))

	// Current status
	b.WriteString("── Current Status ────────────────────\n")
	btCards := BluetoothCards(status.Cards)
	if len(btCards) == 0 {
		b.WriteString("  No Bluetooth audio cards detected.\n")
		b.WriteString("  Pair and connect your headset first.\n\n")
	} else {
		for _, card := range btCards {
			b.WriteString(fmt.Sprintf("  Card:    %s\n", card.Description))
			b.WriteString(fmt.Sprintf("  ID:      %s\n", card.Name))
			b.WriteString(fmt.Sprintf("  Active:  %s\n", card.ActiveProfile))
			b.WriteString("  Profiles:\n")
			for _, p := range card.Profiles {
				avail := "available"
				if !p.Available {
					avail = "unavailable"
				}
				marker := "  "
				if p.Name == card.ActiveProfile {
					marker = "→ "
				}
				b.WriteString(fmt.Sprintf("    %s%s (%s)\n", marker, p.Name, avail))
			}
		}
	}

	// Tools
	b.WriteString("\n── Tools ─────────────────────────────\n")
	for _, tool := range status.Tools {
		state := "MISSING"
		if tool.Found {
			state = "OK"
		}
		b.WriteString(fmt.Sprintf("  %-15s %s\n", tool.Name+":", state))
	}

	// Services
	b.WriteString("\n── Services ──────────────────────────\n")
	for _, svc := range status.Services {
		b.WriteString(fmt.Sprintf("  %-20s %s - %s\n", svc.Title+":", svc.Severity, svc.Message))
	}

	// Plan
	b.WriteString("\n── Planned Action ────────────────────\n")
	b.WriteString(fmt.Sprintf("  %s\n", plan.Message))
	if plan.CardName != "" {
		b.WriteString(fmt.Sprintf("  Card:    %s\n", plan.CardName))
	}
	if plan.ProfileName != "" {
		b.WriteString(fmt.Sprintf("  Profile: %s\n", plan.ProfileName))
	}

	if len(plan.Commands) > 0 {
		b.WriteString("\n  Commands:\n")
		for _, cmd := range plan.Commands {
			b.WriteString(fmt.Sprintf("    • %s\n", cmd.Label))
			b.WriteString(fmt.Sprintf("      %s\n", strings.Join(cmd.Command, " ")))
			if cmd.Risk != "" {
				b.WriteString(fmt.Sprintf("      Risk: %s\n", cmd.Risk))
			}
		}
	}

	if len(plan.Suggestions) > 0 {
		b.WriteString("\n── Suggestions ───────────────────────\n")
		for _, s := range plan.Suggestions {
			b.WriteString(fmt.Sprintf("  → %s\n", s))
		}
	}

	b.WriteString("\n═══════════════════════════════════════\n")
	return b.String()
}

// FormatRepairPlan generates a detailed audio repair plan.
func FormatRepairPlan(status AudioStatus, plan RepairPlan) string {
	var b strings.Builder

	b.WriteString("═══════════════════════════════════════\n")
	b.WriteString("       AUDIO REPAIR PLAN\n")
	b.WriteString("═══════════════════════════════════════\n\n")

	// Current services
	b.WriteString("── Current Services ──────────────────\n")
	for _, svc := range status.Services {
		state := "inactive"
		if svc.Severity == diag.SeverityOK {
			state = "active"
		}
		b.WriteString(fmt.Sprintf("  %-20s %s\n", svc.Title+":", state))
	}

	// Tools
	b.WriteString("\n── Tools ─────────────────────────────\n")
	for _, tool := range status.Tools {
		state := "MISSING"
		if tool.Found {
			state = "OK"
		}
		b.WriteString(fmt.Sprintf("  %-15s %s\n", tool.Name+":", state))
	}

	// Plan
	b.WriteString("\n── Repair Actions ────────────────────\n")
	b.WriteString(fmt.Sprintf("  %s\n\n", plan.Message))

	for i, cmd := range plan.Commands {
		b.WriteString(fmt.Sprintf("  %d. %s\n", i+1, cmd.Label))
		b.WriteString(fmt.Sprintf("     Command: %s\n", strings.Join(cmd.Command, " ")))
		if cmd.Risk != "" {
			b.WriteString(fmt.Sprintf("     Risk:    %s\n", cmd.Risk))
		}
		if cmd.RequiresRoot {
			b.WriteString("     ⚠ Requires root privileges\n")
		}
	}

	// Warnings
	b.WriteString("\n── Warnings ──────────────────────────\n")
	b.WriteString("  • Audio may briefly disconnect during restart.\n")
	b.WriteString("  • Bluetooth devices may need to reconnect.\n")
	b.WriteString("  • All actions require explicit Apply Mode.\n")
	b.WriteString("═══════════════════════════════════════\n")

	return b.String()
}

func printCommands(w io.Writer, commands []diag.SuggestedCommand) {
	if len(commands) == 0 {
		return
	}
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Commands:")
	for _, command := range commands {
		fmt.Fprintf(w, "  - %s\n", command.Label)
		fmt.Fprintf(w, "    command: %s\n", strings.Join(command.Command, " "))
		if command.Risk != "" {
			fmt.Fprintf(w, "    risk: %s\n", command.Risk)
		}
		if command.RequiresRoot {
			fmt.Fprintln(w, "    requires root: yes")
		}
	}
}
