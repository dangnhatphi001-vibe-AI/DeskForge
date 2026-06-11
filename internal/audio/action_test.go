package audio

import (
	"context"
	"testing"

	"github.com/dangnhatphi001/deskforge/internal/system"
)

const pactlCardsMulti = `
Card #45
	Name: alsa_card.pci-0000_00_1f.3
	Properties:
		device.description = "Built-in Audio"
	Profiles:
		output:analog-stereo: Analog Stereo Output (available: yes)
	Active Profile: output:analog-stereo

Card #46
	Name: bluez_card.11_22_33_44_55_66
	Properties:
		device.description = "Example Headset"
	Profiles:
		a2dp-sink: High Fidelity Playback (A2DP Sink) (available: yes)
		headset-head-unit: Headset Head Unit (HSP/HFP) (available: yes)
		handsfree-head-unit: Handsfree Head Unit (HFP) (available: no)
	Active Profile: a2dp-sink
`

func TestBuildProfileSwitchPlanMusicAlreadyOnProfile(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	runner.AddPath("pactl", "/usr/bin/pactl")
	runner.AddPath("wpctl", "/usr/bin/wpctl")
	runner.AddPath("systemctl", "/usr/bin/systemctl")

	// Set up pactl list cards output - already on a2dp
	runner.SetResult("pactl", []string{"list", "cards"}, system.CommandResult{
		Stdout:   pactlCardsMulti,
		ExitCode: 0,
	})
	// Set up wpctl status
	runner.SetResult("wpctl", []string{"status"}, system.CommandResult{
		Stdout:   "Audio\n ├─ Sink\n └─ Source",
		ExitCode: 0,
	})
	// Set up systemctl checks
	runner.SetResult("systemctl", []string{"--user", "is-active", "pipewire"}, system.CommandResult{
		Stdout:   "active",
		ExitCode: 0,
	})
	runner.SetResult("systemctl", []string{"--user", "is-active", "wireplumber"}, system.CommandResult{
		Stdout:   "active",
		ExitCode: 0,
	})
	runner.SetResult("systemctl", []string{"is-active", "bluetooth"}, system.CommandResult{
		Stdout:   "active",
		ExitCode: 0,
	})

	svc := NewService(runner)
	_, profilePlan, err := svc.BuildProfileSwitchPlan(context.Background(), "music")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Already on a2dp-sink, so should say "already on"
	if profilePlan.Message == "" {
		t.Fatal("expected message")
	}
}

func TestBuildProfileSwitchPlanCallNeedsSwitch(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	runner.AddPath("pactl", "/usr/bin/pactl")
	runner.AddPath("wpctl", "/usr/bin/wpctl")
	runner.AddPath("systemctl", "/usr/bin/systemctl")

	runner.SetResult("pactl", []string{"list", "cards"}, system.CommandResult{
		Stdout:   pactlCardsMulti,
		ExitCode: 0,
	})
	runner.SetResult("wpctl", []string{"status"}, system.CommandResult{
		Stdout:   "Audio",
		ExitCode: 0,
	})
	runner.SetResult("systemctl", []string{"--user", "is-active", "pipewire"}, system.CommandResult{
		Stdout: "active", ExitCode: 0,
	})
	runner.SetResult("systemctl", []string{"--user", "is-active", "wireplumber"}, system.CommandResult{
		Stdout: "active", ExitCode: 0,
	})
	runner.SetResult("systemctl", []string{"is-active", "bluetooth"}, system.CommandResult{
		Stdout: "active", ExitCode: 0,
	})

	svc := NewService(runner)
	plan, profilePlan, err := svc.BuildProfileSwitchPlan(context.Background(), "call")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(plan.Steps) != 1 {
		t.Fatalf("expected 1 step, got %d", len(plan.Steps))
	}
	if profilePlan.CardName == "" {
		t.Fatal("expected card name")
	}
	if profilePlan.ProfileName == "" {
		t.Fatal("expected profile name")
	}
	// Should recommend headset-head-unit for call mode
	if profilePlan.ProfileName != "headset-head-unit" {
		t.Fatalf("expected headset-head-unit, got %q", profilePlan.ProfileName)
	}
}

func TestBuildProfileSwitchPlanNoBluetooth(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	runner.AddPath("pactl", "/usr/bin/pactl")
	runner.AddPath("wpctl", "/usr/bin/wpctl")
	runner.AddPath("systemctl", "/usr/bin/systemctl")

	// Only built-in audio, no bluetooth
	runner.SetResult("pactl", []string{"list", "cards"}, system.CommandResult{
		Stdout: `Card #45
	Name: alsa_card.pci-0000_00_1f.3
	Properties:
		device.description = "Built-in Audio"
	Profiles:
		output:analog-stereo: Analog Stereo Output (available: yes)
	Active Profile: output:analog-stereo
`,
		ExitCode: 0,
	})
	runner.SetResult("wpctl", []string{"status"}, system.CommandResult{
		Stdout: "Audio", ExitCode: 0,
	})
	runner.SetResult("systemctl", []string{"--user", "is-active", "pipewire"}, system.CommandResult{
		Stdout: "active", ExitCode: 0,
	})
	runner.SetResult("systemctl", []string{"--user", "is-active", "wireplumber"}, system.CommandResult{
		Stdout: "active", ExitCode: 0,
	})
	runner.SetResult("systemctl", []string{"is-active", "bluetooth"}, system.CommandResult{
		Stdout: "active", ExitCode: 0,
	})

	svc := NewService(runner)
	_, profilePlan, err := svc.BuildProfileSwitchPlan(context.Background(), "music")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if profilePlan.CardName != "" {
		t.Fatal("expected no card name for non-bluetooth")
	}
}

func TestBuildRepairPlanWithoutBluetooth(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	svc := NewService(runner)

	plan, repairPlan := svc.BuildRepairPlan(context.Background(), false)
	if len(plan.Steps) != 2 {
		t.Fatalf("expected 2 steps, got %d", len(plan.Steps))
	}
	if len(repairPlan.Commands) != 2 {
		t.Fatalf("expected 2 commands, got %d", len(repairPlan.Commands))
	}
}

func TestBuildRepairPlanWithBluetooth(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	svc := NewService(runner)

	plan, repairPlan := svc.BuildRepairPlan(context.Background(), true)
	if len(plan.Steps) != 3 {
		t.Fatalf("expected 3 steps, got %d", len(plan.Steps))
	}
	if len(repairPlan.Commands) != 3 {
		t.Fatalf("expected 3 commands, got %d", len(repairPlan.Commands))
	}

	// Verify the last step is bluetooth
	lastStep := plan.Steps[2]
	if !lastStep.RequiresRoot {
		t.Fatal("bluetooth step should require root")
	}
}

func TestVerifyProfileSwitch(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	runner.AddPath("pactl", "/usr/bin/pactl")
	runner.AddPath("wpctl", "/usr/bin/wpctl")
	runner.AddPath("systemctl", "/usr/bin/systemctl")

	runner.SetResult("pactl", []string{"list", "cards"}, system.CommandResult{
		Stdout:   pactlCardsMulti,
		ExitCode: 0,
	})
	runner.SetResult("wpctl", []string{"status"}, system.CommandResult{
		Stdout: "Audio", ExitCode: 0,
	})
	runner.SetResult("systemctl", []string{"--user", "is-active", "pipewire"}, system.CommandResult{
		Stdout: "active", ExitCode: 0,
	})
	runner.SetResult("systemctl", []string{"--user", "is-active", "wireplumber"}, system.CommandResult{
		Stdout: "active", ExitCode: 0,
	})
	runner.SetResult("systemctl", []string{"is-active", "bluetooth"}, system.CommandResult{
		Stdout: "active", ExitCode: 0,
	})

	svc := NewService(runner)

	// Current active is a2dp-sink, so verifying a2dp-sink should succeed
	ok, err := svc.VerifyProfileSwitch(context.Background(), "bluez_card.11_22_33_44_55_66", "a2dp-sink")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Fatal("expected verification to pass")
	}

	// Verifying a different profile should fail
	ok, err = svc.VerifyProfileSwitch(context.Background(), "bluez_card.11_22_33_44_55_66", "headset-head-unit")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Fatal("expected verification to fail")
	}
}

func TestExecuteProfileSwitch(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	runner.AddPath("pactl", "/usr/bin/pactl")

	runner.SetResult("pactl", []string{"set-card-profile", "bluez_card.11_22_33_44_55_66", "headset-head-unit"}, system.CommandResult{
		ExitCode: 0,
	})

	svc := NewService(runner)
	err := svc.ExecuteProfileSwitch(context.Background(), "bluez_card.11_22_33_44_55_66", "headset-head-unit")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Verify the command was called
	if len(runner.Calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(runner.Calls))
	}
	if runner.Calls[0].Command != "pactl" {
		t.Fatalf("expected pactl, got %s", runner.Calls[0].Command)
	}
}

func TestExecuteProfileSwitchFailure(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	runner.AddPath("pactl", "/usr/bin/pactl")

	runner.SetResult("pactl", []string{"set-card-profile", "bad_card", "bad_profile"}, system.CommandResult{
		Stderr:   "No such card",
		ExitCode: 1,
	})

	svc := NewService(runner)
	err := svc.ExecuteProfileSwitch(context.Background(), "bad_card", "bad_profile")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestExecuteServiceRestart(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	runner.AddPath("systemctl", "/usr/bin/systemctl")

	runner.SetResult("systemctl", []string{"--user", "restart", "pipewire"}, system.CommandResult{
		ExitCode: 0,
	})

	svc := NewService(runner)
	err := svc.ExecuteServiceRestart(context.Background(), "pipewire", false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestExecuteServiceRestartSystem(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	runner.AddPath("systemctl", "/usr/bin/systemctl")

	runner.SetResult("systemctl", []string{"restart", "bluetooth"}, system.CommandResult{
		ExitCode: 0,
	})

	svc := NewService(runner)
	err := svc.ExecuteServiceRestart(context.Background(), "bluetooth", true)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRollbackStepPresent(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	runner.AddPath("pactl", "/usr/bin/pactl")
	runner.AddPath("wpctl", "/usr/bin/wpctl")
	runner.AddPath("systemctl", "/usr/bin/systemctl")

	runner.SetResult("pactl", []string{"list", "cards"}, system.CommandResult{
		Stdout:   pactlCardsMulti,
		ExitCode: 0,
	})
	runner.SetResult("wpctl", []string{"status"}, system.CommandResult{
		Stdout: "Audio", ExitCode: 0,
	})
	runner.SetResult("systemctl", []string{"--user", "is-active", "pipewire"}, system.CommandResult{
		Stdout: "active", ExitCode: 0,
	})
	runner.SetResult("systemctl", []string{"--user", "is-active", "wireplumber"}, system.CommandResult{
		Stdout: "active", ExitCode: 0,
	})
	runner.SetResult("systemctl", []string{"is-active", "bluetooth"}, system.CommandResult{
		Stdout: "active", ExitCode: 0,
	})

	svc := NewService(runner)
	plan, _, err := svc.BuildProfileSwitchPlan(context.Background(), "call")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(plan.Steps) == 0 {
		t.Fatal("expected at least one step")
	}

	step := plan.Steps[0]
	if step.Rollback == nil {
		t.Fatal("expected rollback step to be present")
	}
	if step.Rollback.Command == nil {
		t.Fatal("expected rollback command")
	}
}
