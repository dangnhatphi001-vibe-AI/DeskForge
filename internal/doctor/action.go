package doctor

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/dangnhatphi001/deskforge/internal/action"
	"github.com/dangnhatphi001/deskforge/internal/diag"
	"github.com/dangnhatphi001/deskforge/internal/safety"
	"github.com/dangnhatphi001/deskforge/internal/system"
)

// BuildSafeFixPlan creates an action plan for safe doctor fixes.
// Returns both the action plan and the display-safe fix plan.
func BuildSafeFixPlan(ctx context.Context, runner system.CommandRunner, report ScanReport) (action.Plan, SafeFixPlan) {
	steps := []action.Step{}
	commands := []diag.SuggestedCommand{}
	message := "Safe fixes available. Each fix requires explicit --apply to execute."

	// Check for failed user services
	if system.HasCommand(runner, "systemctl") {
		steps = append(steps, action.Step{
			Description:    "List failed user services",
			Command:        []string{"systemctl", "--user", "--failed"},
			Risk:           action.RiskLow,
			RequiresRoot:   false,
			ExpectedChange: "Display failed services for review",
		})

		commands = append(commands, diag.SuggestedCommand{
			Label:   "Review failed user services",
			Command: []string{"systemctl", "--user", "--failed"},
			Risk:    "Low: read-only service inspection.",
		})
	}

	// Check disk usage
	steps = append(steps, action.Step{
		Description:    "Review disk usage",
		Command:        []string{"df", "-h", "/"},
		Risk:           action.RiskLow,
		RequiresRoot:   false,
		ExpectedChange: "Display disk usage for review",
	})

	commands = append(commands, diag.SuggestedCommand{
		Label:   "Review disk usage",
		Command: []string{"df", "-h", "/"},
		Risk:    "Low: read-only storage inspection.",
	})

	// Check for thumbnail cache cleanup opportunity
	thumbnailDir := safety.ThumbnailCacheDir()
	if thumbnailDir != "" {
		if size, err := safety.DirSizeBytes(thumbnailDir); err == nil && size > 0 {
			sizeStr := safety.FormatBytes(size)
			steps = append(steps, action.Step{
				Description:    fmt.Sprintf("Clear user thumbnail cache (%s)", sizeStr),
				Command:        []string{"rm", "-rf", thumbnailDir},
				Risk:           action.RiskLow,
				RequiresRoot:   false,
				ExpectedChange: fmt.Sprintf("Free %s of thumbnail cache", sizeStr),
			})

			commands = append(commands, diag.SuggestedCommand{
				Label:   fmt.Sprintf("Clear thumbnail cache (%s)", sizeStr),
				Command: []string{"rm", "-rf", thumbnailDir},
				Risk:    "Low: thumbnails regenerate automatically; frees disk space.",
			})
		}
	}

	// Inspect zram if no swap
	if report.Memory.SwapTotalKB == 0 {
		steps = append(steps, action.Step{
			Description:    "Inspect zram devices",
			Command:        []string{"lsblk", "-o", "NAME,SIZE,TYPE", "/dev/zram0"},
			Risk:           action.RiskLow,
			RequiresRoot:   false,
			ExpectedChange: "Display zram device information",
		})

		commands = append(commands, diag.SuggestedCommand{
			Label:   "Inspect zram devices",
			Command: []string{"lsblk", "-o", "NAME,SIZE,TYPE", "/dev/zram0"},
			Risk:    "Low: read-only zram inspection; command may fail if zram is absent.",
		})
	}

	return action.Plan{Steps: steps}, SafeFixPlan{
		Message:  message,
		Commands: commands,
	}
}

// RestartFailedUserServices restarts failed user services that are in the safe whitelist.
func RestartFailedUserServices(ctx context.Context, runner system.CommandRunner) ([]string, error) {
	result, err := runner.Run(ctx, "systemctl", "--user", "--failed", "--no-legend")
	if err != nil {
		return nil, fmt.Errorf("failed to list failed services: %w", err)
	}

	var restarted []string
	for _, line := range splitLines(result.Stdout) {
		service := firstField(line)
		if service == "" {
			continue
		}
		// Remove .service suffix for the whitelist check
		baseService := service
		if filepath.Ext(baseService) == ".service" {
			baseService = baseService[:len(baseService)-len(".service")]
		}

		if !safety.IsSafeService(baseService) {
			continue
		}

		_, err := runner.Run(ctx, "systemctl", "--user", "restart", service)
		if err == nil {
			restarted = append(restarted, service)
		}
	}

	return restarted, nil
}

// ClearThumbnailCache removes the user's thumbnail cache directory.
func ClearThumbnailCache() (int64, error) {
	dir := safety.ThumbnailCacheDir()
	if dir == "" {
		return 0, fmt.Errorf("thumbnail cache directory not found")
	}

	size, err := safety.DirSizeBytes(dir)
	if err != nil {
		return 0, fmt.Errorf("failed to calculate cache size: %w", err)
	}

	if err := os.RemoveAll(dir); err != nil {
		return 0, fmt.Errorf("failed to clear thumbnail cache: %w", err)
	}

	return size, nil
}

func splitLines(s string) []string {
	var lines []string
	for _, line := range splitByNewline(s) {
		if trimmed := trimSpace(line); trimmed != "" {
			lines = append(lines, trimmed)
		}
	}
	return lines
}

func splitByNewline(s string) []string {
	var result []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			result = append(result, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		result = append(result, s[start:])
	}
	return result
}

func trimSpace(s string) string {
	start, end := 0, len(s)
	for start < end && (s[start] == ' ' || s[start] == '\t' || s[start] == '\r') {
		start++
	}
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t' || s[end-1] == '\r') {
		end--
	}
	return s[start:end]
}

func firstField(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' || s[i] == '\t' {
			return s[:i]
		}
	}
	return s
}
