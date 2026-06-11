package safety

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// ConfirmPolicy defines confirmation requirements for actions.
type ConfirmPolicy struct {
	RequiresRoot     bool   `json:"requires_root"`
	RiskLevel        string `json:"risk_level"`
	ConfirmationText string `json:"confirmation_text,omitempty"`
}

// Validate checks if an action can proceed under the current policy.
func (p ConfirmPolicy) Validate(confirmed bool) error {
	if p.RequiresRoot && os.Geteuid() != 0 {
		return fmt.Errorf("this action requires root privileges; run with sudo or as root")
	}
	if p.RiskLevel == "high" && !confirmed {
		return fmt.Errorf("high-risk action requires explicit confirmation")
	}
	return nil
}

// IsRoot returns true if the current process has root privileges.
func IsRoot() bool {
	return os.Geteuid() == 0
}

// ValidateWritePath checks that a path is safe to write to.
// Only paths under the user's home directory are allowed.
func ValidateWritePath(path string) error {
	home := homeDir()
	if home == "" {
		return fmt.Errorf("cannot determine home directory")
	}

	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}

	// Normalize home path
	absHome, err := filepath.Abs(home)
	if err != nil {
		return fmt.Errorf("invalid home path: %w", err)
	}

	if !strings.HasPrefix(absPath, absHome+string(os.PathSeparator)) && absPath != absHome {
		return fmt.Errorf("path %q is outside home directory; refusing to write", path)
	}

	return nil
}

// ValidatePathUnderDir checks that path is under the given directory.
func ValidatePathUnderDir(path, dir string) error {
	absPath, err := filepath.Abs(path)
	if err != nil {
		return fmt.Errorf("invalid path: %w", err)
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return fmt.Errorf("invalid directory: %w", err)
	}
	if !strings.HasPrefix(absPath, absDir+string(os.PathSeparator)) && absPath != absDir {
		return fmt.Errorf("path %q is outside allowed directory %q", path, dir)
	}
	return nil
}

// BackupFile creates a backup of the given file with a .deskforge.bak suffix.
// Returns the backup path.
func BackupFile(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read file for backup: %w", err)
	}

	backupPath := path + ".deskforge.bak"
	if err := os.WriteFile(backupPath, data, 0644); err != nil {
		return "", fmt.Errorf("failed to create backup: %w", err)
	}

	return backupPath, nil
}

// RollbackFile restores a file from its backup.
func RollbackFile(originalPath, backupPath string) error {
	data, err := os.ReadFile(backupPath)
	if err != nil {
		return fmt.Errorf("failed to read backup: %w", err)
	}
	return os.WriteFile(originalPath, data, 0644)
}

// AtomicWrite writes data to a file atomically using temp file + rename.
func AtomicWrite(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".deskforge-tmp-*")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	tmpPath := tmp.Name()

	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		os.Remove(tmpPath)
		return fmt.Errorf("failed to write temp file: %w", err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to close temp file: %w", err)
	}
	if err := os.Chmod(tmpPath, perm); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to set permissions: %w", err)
	}
	if err := os.Rename(tmpPath, path); err != nil {
		os.Remove(tmpPath)
		return fmt.Errorf("failed to rename temp file: %w", err)
	}
	return nil
}

// ServiceRestartWarning returns a warning message for service restart operations.
func ServiceRestartWarning(service string) string {
	switch service {
	case "bluetooth":
		return "WARNING: Restarting Bluetooth will disconnect all active Bluetooth devices."
	case "pipewire", "wireplumber":
		return "WARNING: Audio may briefly disconnect during restart."
	default:
		return fmt.Sprintf("WARNING: Restarting %s may cause brief service interruption.", service)
	}
}

// SafeServices is the whitelist of user services that are safe to restart.
var SafeServices = []string{
	"pipewire",
	"wireplumber",
	"pipewire-pulse",
}

// IsSafeService checks if a service is in the safe whitelist.
func IsSafeService(service string) bool {
	for _, safe := range SafeServices {
		if safe == service {
			return true
		}
	}
	return false
}

// SafeDirectories is the whitelist of directories safe to write to.
var SafeDirectories = []string{
	".local/share/applications",
	".local/state/deskforge",
	".cache",
}

// IsSafeDirectory checks if a path is under a safe directory.
func IsSafeDirectory(path string) bool {
	home := homeDir()
	if home == "" {
		return false
	}
	absPath, err := filepath.Abs(path)
	if err != nil {
		return false
	}
	for _, dir := range SafeDirectories {
		safePath := filepath.Join(home, dir)
		if strings.HasPrefix(absPath, safePath) {
			return true
		}
	}
	return false
}

// ThumbnailCacheDir returns the user's thumbnail cache directory.
func ThumbnailCacheDir() string {
	home := homeDir()
	if home == "" {
		return ""
	}
	return filepath.Join(home, ".cache", "thumbnails")
}

// DirSizeBytes calculates the total size of files in a directory.
func DirSizeBytes(path string) (int64, error) {
	var size int64
	err := filepath.Walk(path, func(_ string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if !info.IsDir() {
			size += info.Size()
		}
		return nil
	})
	return size, err
}

// PlanTimestamp returns a formatted timestamp for plan operations.
func PlanTimestamp() string {
	return time.Now().Format("2006-01-02 15:04:05")
}

func homeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}

// FormatBytes formats bytes into a human-readable string.
func FormatBytes(b int64) string {
	const (
		KB = 1024
		MB = KB * 1024
		GB = MB * 1024
	)
	switch {
	case b >= GB:
		return fmt.Sprintf("%.1f GB", float64(b)/float64(GB))
	case b >= MB:
		return fmt.Sprintf("%.1f MB", float64(b)/float64(MB))
	case b >= KB:
		return fmt.Sprintf("%.1f KB", float64(b)/float64(KB))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

// ConfirmFunc is a function that asks the user for confirmation.
type ConfirmFunc func(message string) bool

// AutoConfirm always returns true. Used for --force mode.
func AutoConfirm(_ string) bool {
	return true
}

// DenyConfirm always returns false. Used for dry-run mode.
func DenyConfirm(_ string) bool {
	return false
}
