package audio

import (
	"context"
	"fmt"

	"github.com/dangnhatphi001/deskforge/internal/diag"
)

func (s Service) PlanProfileMode(ctx context.Context, mode string) (ProfilePlan, error) {
	status, err := s.Status(ctx)
	if err != nil {
		return ProfilePlan{}, err
	}
	card, profile, ok := SelectProfile(status.Cards, mode)
	if !ok {
		return ProfilePlan{
			Mode:    mode,
			Message: fmt.Sprintf("No available Bluetooth %s profile was detected.", mode),
			Suggestions: []string{
				"Pair and connect the headset first.",
				"Run deskforge audio status and verify pactl can list cards.",
				"Check headset firmware or Bluetooth pairing mode if profiles are missing.",
			},
		}, nil
	}
	return ProfilePlan{
		Mode:        mode,
		CardName:    card.Name,
		ProfileName: profile.Name,
		Message:     fmt.Sprintf("DeskForge would switch the Bluetooth card to %s mode.", mode),
		Commands: []diag.SuggestedCommand{
			{
				Label:      "Switch audio profile",
				Command:    []string{"pactl", "set-card-profile", card.Name, profile.Name},
				Risk:       "Low: changes only the current audio card profile for this user session.",
				DryRunOnly: true,
			},
		},
	}, nil
}

func PlanRepair() RepairPlan {
	return RepairPlan{
		Message: "Audio repair: restart PipeWire and WirePlumber services. Optionally restart Bluetooth (requires root).",
		Commands: []diag.SuggestedCommand{
			{
				Label:   "Restart PipeWire user service",
				Command: []string{"systemctl", "--user", "restart", "pipewire"},
				Risk:    "Medium: may briefly interrupt desktop audio.",
			},
			{
				Label:   "Restart WirePlumber user service",
				Command: []string{"systemctl", "--user", "restart", "wireplumber"},
				Risk:    "Medium: may briefly interrupt audio routing.",
			},
			{
				Label:        "Restart Bluetooth system service",
				Command:      []string{"sudo", "systemctl", "restart", "bluetooth"},
				RequiresRoot: true,
				Risk:         "Medium: disconnects active Bluetooth devices.",
			},
		},
	}
}
