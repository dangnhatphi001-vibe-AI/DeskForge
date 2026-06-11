package display

import (
	"os"
	"path/filepath"
	"testing"
)

// testValidator always allows paths - used for testing with temp dirs.
func testValidator(path, dir string) error {
	return nil
}

func TestBuildFixActionPlan(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "test.desktop")
	backup := target + ".deskforge.bak"

	plan := DisplayPlan{
		AppName:      "Test App",
		SourcePath:   "/usr/share/applications/test.desktop",
		TargetPath:   target,
		BackupPath:   backup,
		OriginalExec: "/usr/bin/test --arg",
		PlannedExec:  "/usr/bin/test --arg --enable-features=UseOzonePlatform --ozone-platform=wayland",
		Operations:   []string{"Would copy", "Would backup", "Would patch"},
	}

	actionPlan, err := BuildFixActionPlanWithValidator(plan, testValidator)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(actionPlan.Steps) != 3 {
		t.Fatalf("expected 3 steps, got %d", len(actionPlan.Steps))
	}
}

func TestBuildFixActionPlanAlreadyPatched(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "test.desktop")

	plan := DisplayPlan{
		AppName:      "Test App",
		SourcePath:   "/usr/share/applications/test.desktop",
		TargetPath:   target,
		BackupPath:   target + ".deskforge.bak",
		OriginalExec: "/usr/bin/test --enable-features=UseOzonePlatform --ozone-platform=wayland",
		PlannedExec:  "/usr/bin/test --enable-features=UseOzonePlatform --ozone-platform=wayland",
	}

	actionPlan, err := BuildFixActionPlanWithValidator(plan, testValidator)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Should have 2 steps: copy + backup (no patch)
	if len(actionPlan.Steps) != 2 {
		t.Fatalf("expected 2 steps for already patched, got %d", len(actionPlan.Steps))
	}
}

func TestBuildFixActionPlanPathTraversal(t *testing.T) {
	plan := DisplayPlan{
		TargetPath: "/usr/share/applications/test.desktop",
		BackupPath: "/usr/share/applications/test.desktop.bak",
	}

	_, err := BuildFixActionPlan(plan)
	if err == nil {
		t.Fatal("expected error for path outside user dir")
	}
}

func TestBuildRestoreActionPlan(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "test.desktop")
	backup := target + ".deskforge.bak"

	plan := DisplayPlan{
		TargetPath: target,
		BackupPath: backup,
	}

	actionPlan, err := BuildRestoreActionPlanWithValidator(plan, testValidator)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(actionPlan.Steps) != 1 {
		t.Fatalf("expected 1 step, got %d", len(actionPlan.Steps))
	}
}

func TestBuildRestoreActionPlanPathTraversal(t *testing.T) {
	plan := DisplayPlan{
		TargetPath: "/usr/share/applications/test.desktop",
		BackupPath: "/usr/share/applications/test.desktop.bak",
	}

	_, err := BuildRestoreActionPlan(plan)
	if err == nil {
		t.Fatal("expected error for path outside user dir")
	}
}

func TestApplyFix(t *testing.T) {
	dir := t.TempDir()
	source := filepath.Join(dir, "source.desktop")
	target := filepath.Join(dir, "target.desktop")

	// Create source file
	sourceContent := `[Desktop Entry]
Name=Test App
Exec=/usr/bin/test --arg %U
Type=Application
`
	if err := os.WriteFile(source, []byte(sourceContent), 0644); err != nil {
		t.Fatal(err)
	}

	plan := DisplayPlan{
		AppName:      "Test App",
		SourcePath:   source,
		TargetPath:   target,
		BackupPath:   target + ".deskforge.bak",
		OriginalExec: "/usr/bin/test --arg %U",
		PlannedExec:  "/usr/bin/test --arg --enable-features=UseOzonePlatform --ozone-platform=wayland %U",
	}

	if err := ApplyFixWithValidator(plan, testValidator); err != nil {
		t.Fatalf("apply fix failed: %v", err)
	}

	// Verify target exists
	if _, err := os.Stat(target); os.IsNotExist(err) {
		t.Fatal("target file should exist")
	}

	// Verify backup exists
	backupPath := target + ".deskforge.bak"
	if _, err := os.Stat(backupPath); os.IsNotExist(err) {
		t.Fatal("backup file should exist")
	}
}

func TestApplyRestore(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "test.desktop")
	backup := filepath.Join(dir, "test.desktop.deskforge.bak")

	// Create backup with original content
	if err := os.WriteFile(backup, []byte("original content"), 0644); err != nil {
		t.Fatal(err)
	}
	// Create modified target
	if err := os.WriteFile(target, []byte("modified content"), 0644); err != nil {
		t.Fatal(err)
	}

	plan := DisplayPlan{
		TargetPath: target,
		BackupPath: backup,
	}

	if err := ApplyRestoreWithValidator(plan, testValidator); err != nil {
		t.Fatalf("apply restore failed: %v", err)
	}

	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "original content" {
		t.Fatalf("expected 'original content', got %q", string(data))
	}
}

func TestApplyRestoreNoBackup(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "test.desktop")

	plan := DisplayPlan{
		TargetPath: target,
		BackupPath: "/nonexistent/backup.bak",
	}

	if err := ApplyRestoreWithValidator(plan, testValidator); err == nil {
		t.Fatal("expected error for non-existent backup")
	}
}

func TestReplaceExecLine(t *testing.T) {
	content := `[Desktop Entry]
Name=Test
Exec=/usr/bin/test --arg %U
Type=Application
`

	result := replaceExecLine(content, "/usr/bin/test --arg %U", "/usr/bin/test --arg --enable-features=UseOzonePlatform --ozone-platform=wayland %U")

	expected := `[Desktop Entry]
Name=Test
Exec=/usr/bin/test --arg --enable-features=UseOzonePlatform --ozone-platform=wayland %U
Type=Application
`

	if result != expected {
		t.Fatalf("exec line not replaced correctly.\nGot:\n%s\nExpected:\n%s", result, expected)
	}
}

func TestReplaceExecLineNotFound(t *testing.T) {
	content := `[Desktop Entry]
Name=Test
Exec=/usr/bin/other --arg
`

	result := replaceExecLine(content, "/usr/bin/test --arg", "/usr/bin/test --arg --wayland")

	if result != content {
		t.Fatal("content should be unchanged when exec line not found")
	}
}

func TestUserApplicationsDir(t *testing.T) {
	dir := userApplicationsDir()
	if dir == "" {
		t.Skip("cannot determine user applications dir")
	}
	if !filepath.IsAbs(dir) {
		t.Fatal("expected absolute path")
	}
}
