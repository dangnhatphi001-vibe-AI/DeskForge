package audio

import (
	"context"
	"fmt"
	"strings"

	"github.com/dangnhatphi001/deskforge/internal/action"
	"github.com/dangnhatphi001/deskforge/internal/diag"
)

// BuildProfileSwitchPlan creates an action plan for switching Bluetooth audio profiles.
// It includes rollback steps that restore the original profile if the switch fails verification.
func (s Service) BuildProfileSwitchPlan(ctx context.Context, mode string) (action.Plan, ProfilePlan, error) {
	status, err := s.Status(ctx)
	if err != nil {
		return action.Plan{}, ProfilePlan{}, err
	}

	card, profile, ok := SelectProfile(status.Cards, mode)
	if !ok {
		return action.Plan{}, ProfilePlan{
			Mode:    mode,
			Message: fmt.Sprintf("No available Bluetooth %s profile was detected.", mode),
			Suggestions: []string{
				"Pair and connect the headset first.",
				"Run deskforge audio status and verify pactl can list cards.",
				"Check headset firmware or Bluetooth pairing mode if profiles are missing.",
			},
		}, nil
	}

	// If already on the target profile, no action needed
	if card.ActiveProfile == profile.Name {
		return action.Plan{}, ProfilePlan{
			Mode:        mode,
			CardName:    card.Name,
			ProfileName: profile.Name,
			Message:     fmt.Sprintf("Already on %s profile (%s). No change needed.", mode, profile.Name),
		}, nil
	}

	previousProfile := card.ActiveProfile

	plan := action.Plan{
		Steps: []action.Step{
			{
				Description:    fmt.Sprintf("Switch %s to %s mode", card.Description, mode),
				Command:        []string{"pactl", "set-card-profile", card.Name, profile.Name},
				Risk:           action.RiskLow,
				RequiresRoot:   false,
				ExpectedChange: fmt.Sprintf("Active profile: %s → %s", previousProfile, profile.Name),
				Rollback: &action.RollbackStep{
					Description: fmt.Sprintf("Restore original profile %s", previousProfile),
					Command:     []string{"pactl", "set-card-profile", card.Name, previousProfile},
				},
			},
		},
	}

	profilePlan := ProfilePlan{
		Mode:        mode,
		CardName:    card.Name,
		ProfileName: profile.Name,
		Message:     fmt.Sprintf("Would switch the Bluetooth card to %s mode.", mode),
		Commands: []diag.SuggestedCommand{
			{
				Label:   "Switch audio profile",
				Command: []string{"pactl", "set-card-profile", card.Name, profile.Name},
				Risk:    "Low: changes only the current audio card profile for this user session.",
			},
		},
	}

	return plan, profilePlan, nil
}

// BuildRepairPlan creates an action plan for restarting audio services.
// Only whitelisted services are included. Bluetooth restart requires explicit confirmation.
func (s Service) BuildRepairPlan(ctx context.Context, includeBluetooth bool) (action.Plan, RepairPlan) {
	steps := []action.Step{}
	commands := []diag.SuggestedCommand{}
	message := "Would restart PipeWire and WirePlumber user services."

	steps = append(steps, action.Step{
		Description:    "Restart PipeWire user service",
		Command:        []string{"systemctl", "--user", "restart", "pipewire"},
		Risk:           action.RiskMedium,
		RequiresRoot:   false,
		ExpectedChange: "PipeWire audio server restarted",
	})

	commands = append(commands, diag.SuggestedCommand{
		Label:   "Restart PipeWire user service",
		Command: []string{"systemctl", "--user", "restart", "pipewire"},
		Risk:    "Medium: may briefly interrupt desktop audio.",
	})

	steps = append(steps, action.Step{
		Description:    "Restart WirePlumber user service",
		Command:        []string{"systemctl", "--user", "restart", "wireplumber"},
		Risk:           action.RiskMedium,
		RequiresRoot:   false,
		ExpectedChange: "WirePlumber session manager restarted",
	})

	commands = append(commands, diag.SuggestedCommand{
		Label:   "Restart WirePlumber user service",
		Command: []string{"systemctl", "--user", "restart", "wireplumber"},
		Risk:    "Medium: may briefly interrupt audio routing.",
	})

	if includeBluetooth {
		message = "Would restart PipeWire, WirePlumber, and Bluetooth services."
		steps = append(steps, action.Step{
			Description:    "Restart Bluetooth system service",
			Command:        []string{"sudo", "systemctl", "restart", "bluetooth"},
			Risk:           action.RiskMedium,
			RequiresRoot:   true,
			ExpectedChange: "Bluetooth service restarted; active Bluetooth devices will disconnect",
		})

		commands = append(commands, diag.SuggestedCommand{
			Label:        "Restart Bluetooth system service",
			Command:      []string{"sudo", "systemctl", "restart", "bluetooth"},
			RequiresRoot: true,
			Risk:         "Medium: disconnects active Bluetooth devices.",
		})
	}

	return action.Plan{Steps: steps}, RepairPlan{
		Message:  message,
		Commands: commands,
	}
}

// VerifyProfileSwitch verifies that the card's active profile matches the expected profile.
func (s Service) VerifyProfileSwitch(ctx context.Context, cardName, expectedProfile string) (bool, error) {
	status, err := s.Status(ctx)
	if err != nil {
		return false, err
	}

	for _, card := range status.Cards {
		if card.Name == cardName {
			return card.ActiveProfile == expectedProfile, nil
		}
	}
	return false, fmt.Errorf("card %q not found after profile switch", cardName)
}

// ExecuteProfileSwitch executes the pactl set-card-profile command.
func (s Service) ExecuteProfileSwitch(ctx context.Context, cardName, profileName string) error {
	result, err := s.Runner.Run(ctx, "pactl", "set-card-profile", cardName, profileName)
	if err != nil {
		return fmt.Errorf("failed to set card profile: %w (stderr: %s)", err, strings.TrimSpace(result.Stderr))
	}
	return nil
}

// ExecuteServiceRestart executes a systemctl restart command.
func (s Service) ExecuteServiceRestart(ctx context.Context, service string, isSystem bool) error {
	args := []string{"--user", "restart", service}
	if isSystem {
		args = []string{"restart", service}
	}

	result, err := s.Runner.Run(ctx, "systemctl", args...)
	if err != nil {
		return fmt.Errorf("failed to restart %s: %w (stderr: %s)", service, err, strings.TrimSpace(result.Stderr))
	}
	return nil
}

// PrintApplyResult prints the result of an action execution.
func PrintApplyResult(w fmt.Stringer, module string, result action.Result) {
	// This is handled by the CLI output formatting
}
