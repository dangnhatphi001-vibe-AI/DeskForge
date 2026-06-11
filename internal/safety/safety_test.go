package safety

import (
	"os"
	"path/filepath"
	"testing"
)

func TestIsRoot(t *testing.T) {
	// This test just verifies the function runs without error
	result := IsRoot()
	// We can't assert the actual value since it depends on the test environment
	_ = result
}

func TestValidateWritePathSafe(t *testing.T) {
	home := homeDir()
	if home == "" {
		t.Skip("cannot determine home directory")
	}

	safePath := filepath.Join(home, ".local", "share", "applications", "test.desktop")
	if err := ValidateWritePath(safePath); err != nil {
		t.Fatalf("expected safe path to be valid: %v", err)
	}
}

func TestValidateWritePathUnsafe(t *testing.T) {
	unsafePaths := []string{
		"/usr/share/applications/test.desktop",
		"/etc/test.conf",
		"/var/log/test.log",
	}

	for _, path := range unsafePaths {
		if err := ValidateWritePath(path); err == nil {
			t.Fatalf("expected path %q to be rejected", path)
		}
	}
}

func TestValidatePathUnderDir(t *testing.T) {
	dir := t.TempDir()
	safePath := filepath.Join(dir, "subdir", "file.txt")

	if err := ValidatePathUnderDir(safePath, dir); err != nil {
		t.Fatalf("expected path under dir to be valid: %v", err)
	}
}

func TestValidatePathUnderDirReject(t *testing.T) {
	dir := t.TempDir()
	outsidePath := "/tmp/outside/file.txt"

	if err := ValidatePathUnderDir(outsidePath, dir); err == nil {
		t.Fatal("expected path outside dir to be rejected")
	}
}

func TestBackupFile(t *testing.T) {
	dir := t.TempDir()
	original := filepath.Join(dir, "test.txt")
	content := "hello world"

	if err := os.WriteFile(original, []byte(content), 0644); err != nil {
		t.Fatal(err)
	}

	backupPath, err := BackupFile(original)
	if err != nil {
		t.Fatalf("backup failed: %v", err)
	}
	defer os.Remove(backupPath)

	expectedBackup := original + ".deskforge.bak"
	if backupPath != expectedBackup {
		t.Fatalf("expected backup path %q, got %q", expectedBackup, backupPath)
	}

	data, err := os.ReadFile(backupPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != content {
		t.Fatalf("backup content mismatch: %q", string(data))
	}
}

func TestRollbackFile(t *testing.T) {
	dir := t.TempDir()
	original := filepath.Join(dir, "test.txt")
	backup := filepath.Join(dir, "test.txt.deskforge.bak")

	if err := os.WriteFile(original, []byte("modified"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(backup, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}

	if err := RollbackFile(original, backup); err != nil {
		t.Fatalf("rollback failed: %v", err)
	}

	data, err := os.ReadFile(original)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "original" {
		t.Fatalf("expected 'original', got %q", string(data))
	}
}

func TestAtomicWrite(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.txt")

	if err := AtomicWrite(path, []byte("hello"), 0644); err != nil {
		t.Fatalf("atomic write failed: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "hello" {
		t.Fatalf("expected 'hello', got %q", string(data))
	}
}

func TestSafeServices(t *testing.T) {
	if !IsSafeService("pipewire") {
		t.Fatal("expected pipewire to be safe")
	}
	if !IsSafeService("wireplumber") {
		t.Fatal("expected wireplumber to be safe")
	}
	if !IsSafeService("pipewire-pulse") {
		t.Fatal("expected pipewire-pulse to be safe")
	}
	if IsSafeService("bluetooth") {
		t.Fatal("bluetooth should NOT be safe (requires root)")
	}
	if IsSafeService("NetworkManager") {
		t.Fatal("NetworkManager should NOT be safe")
	}
}

func TestSafeDirectories(t *testing.T) {
	home := homeDir()
	if home == "" {
		t.Skip("cannot determine home directory")
	}

	safePaths := []string{
		filepath.Join(home, ".local", "share", "applications", "test.desktop"),
		filepath.Join(home, ".local", "state", "deskforge", "history.jsonl"),
		filepath.Join(home, ".cache", "thumbnails", "test.png"),
	}

	for _, path := range safePaths {
		if !IsSafeDirectory(path) {
			t.Fatalf("expected %q to be safe", path)
		}
	}

	unsafePaths := []string{
		"/usr/share/applications/test.desktop",
		"/etc/test.conf",
	}

	for _, path := range unsafePaths {
		if IsSafeDirectory(path) {
			t.Fatalf("expected %q to be unsafe", path)
		}
	}
}

func TestThumbnailCacheDir(t *testing.T) {
	dir := ThumbnailCacheDir()
	home := homeDir()
	if home == "" {
		t.Skip("cannot determine home directory")
	}

	expected := filepath.Join(home, ".cache", "thumbnails")
	if dir != expected {
		t.Fatalf("expected %q, got %q", expected, dir)
	}
}

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		input    int64
		expected string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1048576, "1.0 MB"},
		{1073741824, "1.0 GB"},
	}

	for _, tt := range tests {
		result := FormatBytes(tt.input)
		if result != tt.expected {
			t.Errorf("FormatBytes(%d) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestServiceRestartWarning(t *testing.T) {
	warning := ServiceRestartWarning("bluetooth")
	if warning == "" {
		t.Fatal("expected non-empty warning")
	}

	warning = ServiceRestartWarning("pipewire")
	if warning == "" {
		t.Fatal("expected non-empty warning")
	}

	warning = ServiceRestartWarning("unknown")
	if warning == "" {
		t.Fatal("expected non-empty warning")
	}
}

func TestAutoConfirm(t *testing.T) {
	if !AutoConfirm("test") {
		t.Fatal("expected AutoConfirm to return true")
	}
}

func TestDenyConfirm(t *testing.T) {
	if DenyConfirm("test") {
		t.Fatal("expected DenyConfirm to return false")
	}
}

func TestPlanTimestamp(t *testing.T) {
	ts := PlanTimestamp()
	if ts == "" {
		t.Fatal("expected non-empty timestamp")
	}
}

func TestValidateWritePathHomeDir(t *testing.T) {
	home := homeDir()
	if home == "" {
		t.Skip("cannot determine home directory")
	}

	if err := ValidateWritePath(home); err != nil {
		t.Fatalf("expected home dir to be valid: %v", err)
	}
}

func TestBackupFileNotExist(t *testing.T) {
	_, err := BackupFile("/nonexistent/file.txt")
	if err == nil {
		t.Fatal("expected error for non-existent file")
	}
}

func TestRollbackFileNotExist(t *testing.T) {
	dir := t.TempDir()
	original := filepath.Join(dir, "test.txt")
	backup := filepath.Join(dir, "nonexistent.bak")

	if err := RollbackFile(original, backup); err == nil {
		t.Fatal("expected error for non-existent backup")
	}
}
