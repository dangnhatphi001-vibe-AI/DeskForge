package doctor

import (
	"context"
	"testing"

	"github.com/dangnhatphi001/deskforge/internal/system"
)

func TestBuildSafeFixPlanBasic(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	runner.AddPath("systemctl", "/usr/bin/systemctl")

	report := ScanReport{
		Memory: MemoryInfo{
			MemTotalKB:  8 * 1024 * 1024,
			SwapTotalKB: 2 * 1024 * 1024,
		},
	}

	plan, fixPlan := BuildSafeFixPlan(context.Background(), runner, report)

	if len(plan.Steps) < 2 {
		t.Fatalf("expected at least 2 steps, got %d", len(plan.Steps))
	}
	if fixPlan.Message == "" {
		t.Fatal("expected non-empty message")
	}
	if len(fixPlan.Commands) < 2 {
		t.Fatalf("expected at least 2 commands, got %d", len(fixPlan.Commands))
	}
}

func TestBuildSafeFixPlanNoSwap(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	runner.AddPath("systemctl", "/usr/bin/systemctl")

	report := ScanReport{
		Memory: MemoryInfo{
			MemTotalKB:  4 * 1024 * 1024,
			SwapTotalKB: 0,
		},
	}

	plan, _ := BuildSafeFixPlan(context.Background(), runner, report)

	// Should include zram inspection step when no swap
	foundZram := false
	for _, step := range plan.Steps {
		if len(step.Command) > 0 && step.Command[0] == "lsblk" {
			foundZram = true
			break
		}
	}
	if !foundZram {
		t.Fatal("expected zram inspection step when no swap")
	}
}

func TestBuildSafeFixPlanWithSystemctl(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	runner.AddPath("systemctl", "/usr/bin/systemctl")

	report := ScanReport{}

	plan, _ := BuildSafeFixPlan(context.Background(), runner, report)

	// Should include systemctl --user --failed step
	foundSystemctl := false
	for _, step := range plan.Steps {
		if len(step.Command) > 0 && step.Command[0] == "systemctl" {
			foundSystemctl = true
			break
		}
	}
	if !foundSystemctl {
		t.Fatal("expected systemctl step")
	}
}

func TestBuildSafeFixPlanNoSystemctl(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	// Don't add systemctl path

	report := ScanReport{}

	plan, _ := BuildSafeFixPlan(context.Background(), runner, report)

	// Should NOT include systemctl step
	foundSystemctl := false
	for _, step := range plan.Steps {
		if len(step.Command) > 0 && step.Command[0] == "systemctl" {
			foundSystemctl = true
			break
		}
	}
	if foundSystemctl {
		t.Fatal("should not have systemctl step when systemctl not found")
	}
}

func TestRestartFailedUserServices(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	runner.AddPath("systemctl", "/usr/bin/systemctl")

	// Set up failed services list
	runner.SetResult("systemctl", []string{"--user", "--failed", "--no-legend"}, system.CommandResult{
		Stdout:   "pipewire.service loaded failed failed PipeWire Multimedia Service\n",
		ExitCode: 0,
	})

	// Set up successful restart
	runner.SetResult("systemctl", []string{"--user", "restart", "pipewire.service"}, system.CommandResult{
		ExitCode: 0,
	})

	restarted, err := RestartFailedUserServices(context.Background(), runner)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(restarted) != 1 {
		t.Fatalf("expected 1 restarted service, got %d", len(restarted))
	}
	if restarted[0] != "pipewire.service" {
		t.Fatalf("expected pipewire.service, got %q", restarted[0])
	}
}

func TestRestartFailedUserServicesSkipsUnsafe(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	runner.AddPath("systemctl", "/usr/bin/systemctl")

	// Include an unsafe service
	runner.SetResult("systemctl", []string{"--user", "--failed", "--no-legend"}, system.CommandResult{
		Stdout:   "NetworkManager.service loaded failed failed Network Manager\nbluetooth.service loaded failed failed Bluetooth\n",
		ExitCode: 0,
	})

	restarted, err := RestartFailedUserServices(context.Background(), runner)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Neither NetworkManager nor bluetooth is in the safe whitelist
	if len(restarted) != 0 {
		t.Fatalf("expected 0 restarted, got %d: %v", len(restarted), restarted)
	}
}

func TestRestartFailedUserServicesEmptyList(t *testing.T) {
	runner := system.NewFakeCommandRunner()
	runner.AddPath("systemctl", "/usr/bin/systemctl")

	runner.SetResult("systemctl", []string{"--user", "--failed", "--no-legend"}, system.CommandResult{
		Stdout:   "",
		ExitCode: 0,
	})

	restarted, err := RestartFailedUserServices(context.Background(), runner)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(restarted) != 0 {
		t.Fatalf("expected 0 restarted, got %d", len(restarted))
	}
}

func TestSplitLines(t *testing.T) {
	input := "line1\nline2\n\nline3\n"
	lines := splitLines(input)
	if len(lines) != 3 {
		t.Fatalf("expected 3 lines, got %d: %v", len(lines), lines)
	}
}

func TestFirstField(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"pipewire.service loaded failed", "pipewire.service"},
		{"single", "single"},
		{"", ""},
		{"  leading", ""},
	}

	for _, tt := range tests {
		result := firstField(tt.input)
		if result != tt.expected {
			t.Errorf("firstField(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}
