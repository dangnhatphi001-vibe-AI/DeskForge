package display

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/dangnhatphi001/deskforge/internal/action"
	"github.com/dangnhatphi001/deskforge/internal/safety"
)

// PathValidator validates paths for write operations.
type PathValidator func(path, dir string) error

// defaultPathValidator uses the safety package.
func defaultPathValidator(path, dir string) error {
	return safety.ValidatePathUnderDir(path, dir)
}

// BuildFixActionPlan creates an action plan from a display fix plan.
func BuildFixActionPlan(plan DisplayPlan) (action.Plan, error) {
	return BuildFixActionPlanWithValidator(plan, defaultPathValidator)
}

// BuildFixActionPlanWithValidator creates an action plan with a custom path validator.
func BuildFixActionPlanWithValidator(plan DisplayPlan, validate PathValidator) (action.Plan, error) {
	if plan.TargetPath == "" {
		return action.Plan{}, fmt.Errorf("no target path specified")
	}

	// Validate target path is under user applications dir
	userDir := userApplicationsDir()
	if userDir == "" {
		return action.Plan{}, fmt.Errorf("cannot determine user applications directory")
	}

	targetPath := plan.TargetPath
	if err := validate(targetPath, userDir); err != nil {
		return action.Plan{}, fmt.Errorf("refusing to write outside user applications directory: %w", err)
	}

	steps := []action.Step{}

	// Step 1: Copy system desktop file to user-local if needed
	if plan.SourcePath != plan.TargetPath {
		steps = append(steps, action.Step{
			Description:    fmt.Sprintf("Copy system desktop file to %s", plan.TargetPath),
			Command:        []string{"cp", plan.SourcePath, plan.TargetPath},
			Risk:           action.RiskLow,
			RequiresRoot:   false,
			ExpectedChange: fmt.Sprintf("Create user-local copy at %s", plan.TargetPath),
		})
	}

	// Step 2: Create backup
	steps = append(steps, action.Step{
		Description:    fmt.Sprintf("Create backup at %s", plan.BackupPath),
		Command:        []string{"cp", plan.TargetPath, plan.BackupPath},
		Risk:           action.RiskLow,
		RequiresRoot:   false,
		ExpectedChange: fmt.Sprintf("Backup saved to %s", plan.BackupPath),
	})

	// Step 3: Patch Exec line (only if not already patched)
	if plan.OriginalExec != plan.PlannedExec {
		steps = append(steps, action.Step{
			Description:    "Patch Exec line with Wayland flags",
			Risk:           action.RiskLow,
			RequiresRoot:   false,
			ExpectedChange: fmt.Sprintf("Exec: %s → %s", plan.OriginalExec, plan.PlannedExec),
		})
	}

	return action.Plan{Steps: steps}, nil
}

// BuildRestoreActionPlan creates an action plan from a display restore plan.
func BuildRestoreActionPlan(plan DisplayPlan) (action.Plan, error) {
	return BuildRestoreActionPlanWithValidator(plan, defaultPathValidator)
}

// BuildRestoreActionPlanWithValidator creates an action plan with a custom path validator.
func BuildRestoreActionPlanWithValidator(plan DisplayPlan, validate PathValidator) (action.Plan, error) {
	if plan.BackupPath == "" {
		return action.Plan{}, fmt.Errorf("no backup path specified")
	}

	// Validate target path
	userDir := userApplicationsDir()
	if userDir == "" {
		return action.Plan{}, fmt.Errorf("cannot determine user applications directory")
	}

	if err := validate(plan.TargetPath, userDir); err != nil {
		return action.Plan{}, fmt.Errorf("refusing to restore outside user applications directory: %w", err)
	}

	steps := []action.Step{
		{
			Description:    fmt.Sprintf("Restore %s from backup %s", plan.TargetPath, plan.BackupPath),
			Command:        []string{"cp", plan.BackupPath, plan.TargetPath},
			Risk:           action.RiskLow,
			RequiresRoot:   false,
			ExpectedChange: fmt.Sprintf("Restored %s from backup", plan.TargetPath),
		},
	}

	return action.Plan{Steps: steps}, nil
}

// ApplyFix executes the display fix plan by performing file operations.
func ApplyFix(plan DisplayPlan) error {
	return ApplyFixWithValidator(plan, defaultPathValidator)
}

// ApplyFixWithValidator executes with a custom path validator.
func ApplyFixWithValidator(plan DisplayPlan, validate PathValidator) error {
	userDir := userApplicationsDir()
	if userDir == "" {
		return fmt.Errorf("cannot determine user applications directory")
	}

	// Ensure user applications directory exists
	if err := os.MkdirAll(userDir, 0755); err != nil {
		return fmt.Errorf("failed to create user applications directory: %w", err)
	}

	// Validate target path
	if err := validate(plan.TargetPath, userDir); err != nil {
		return fmt.Errorf("path validation failed: %w", err)
	}

	// Step 1: Copy system file to user-local if needed
	if plan.SourcePath != plan.TargetPath {
		data, err := os.ReadFile(plan.SourcePath)
		if err != nil {
			return fmt.Errorf("failed to read source file: %w", err)
		}
		if err := safety.AtomicWrite(plan.TargetPath, data, 0644); err != nil {
			return fmt.Errorf("failed to copy desktop file: %w", err)
		}
	}

	// Step 2: Create backup
	if _, err := safety.BackupFile(plan.TargetPath); err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}

	// Step 3: Patch the Exec line if needed
	if plan.OriginalExec != plan.PlannedExec {
		data, err := os.ReadFile(plan.TargetPath)
		if err != nil {
			return fmt.Errorf("failed to read desktop file for patching: %w", err)
		}

		patched := replaceExecLine(string(data), plan.OriginalExec, plan.PlannedExec)
		if err := safety.AtomicWrite(plan.TargetPath, []byte(patched), 0644); err != nil {
			return fmt.Errorf("failed to write patched desktop file: %w", err)
		}
	}

	return nil
}

// ApplyRestore executes the display restore plan.
func ApplyRestore(plan DisplayPlan) error {
	return ApplyRestoreWithValidator(plan, defaultPathValidator)
}

// ApplyRestoreWithValidator executes with a custom path validator.
func ApplyRestoreWithValidator(plan DisplayPlan, validate PathValidator) error {
	userDir := userApplicationsDir()
	if userDir == "" {
		return fmt.Errorf("cannot determine user applications directory")
	}

	if err := validate(plan.TargetPath, userDir); err != nil {
		return fmt.Errorf("path validation failed: %w", err)
	}

	backupPath := plan.BackupPath
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		return fmt.Errorf("backup file not found: %s", backupPath)
	}

	data, err := os.ReadFile(backupPath)
	if err != nil {
		return fmt.Errorf("failed to read backup: %w", err)
	}

	if err := safety.AtomicWrite(plan.TargetPath, data, 0644); err != nil {
		return fmt.Errorf("failed to restore: %w", err)
	}

	return nil
}

// replaceExecLine replaces the Exec= line in a desktop file content.
func replaceExecLine(content, oldExec, newExec string) string {
	oldLine := "Exec=" + oldExec
	newLine := "Exec=" + newExec
	result := content

	// Try exact line replacement first
	idx := 0
	for idx < len(result) {
		lineStart := idx
		lineEnd := idx
		for lineEnd < len(result) && result[lineEnd] != '\n' {
			lineEnd++
		}
		line := result[lineStart:lineEnd]
		if line == oldLine {
			result = result[:lineStart] + newLine + result[lineEnd:]
			return result
		}
		idx = lineEnd + 1
	}

	return result
}

func userApplicationsDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "share", "applications")
}
