package system

import (
	"context"
	"strings"

	"github.com/dangnhatphi001/deskforge/internal/diag"
)

func IsUserServiceActive(ctx context.Context, runner CommandRunner, service string) diag.CheckResult {
	return checkService(ctx, runner, "user", service, []string{"--user", "is-active", service})
}

func IsSystemServiceActive(ctx context.Context, runner CommandRunner, service string) diag.CheckResult {
	return checkService(ctx, runner, "system", service, []string{"is-active", service})
}

func checkService(ctx context.Context, runner CommandRunner, scope, service string, args []string) diag.CheckResult {
	id := scope + "_service_" + strings.TrimSuffix(service, ".service")
	if !HasCommand(runner, "systemctl") {
		return diag.CheckResult{
			ID:       id,
			Title:    service + " service",
			Severity: diag.SeverityInfo,
			Message:  "systemctl is not available; service status was not checked",
		}
	}

	result, err := runner.Run(ctx, "systemctl", args...)
	state := strings.TrimSpace(result.Stdout)
	if state == "active" && err == nil {
		return diag.CheckResult{
			ID:       id,
			Title:    service + " service",
			Severity: diag.SeverityOK,
			Message:  scope + " service is active",
			Details:  []string{"state: active"},
		}
	}
	if state == "" {
		state = strings.TrimSpace(result.Stderr)
	}
	if state == "" {
		state = "unknown"
	}
	return diag.CheckResult{
		ID:       id,
		Title:    service + " service",
		Severity: diag.SeverityWarning,
		Message:  scope + " service is not active",
		Details:  []string{"state: " + state},
		Suggestions: []string{
			"Use the repair command to view a safe restart plan.",
		},
	}
}
