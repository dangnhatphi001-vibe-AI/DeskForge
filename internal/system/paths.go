package system

import (
	"os"
	"path/filepath"
	"strings"
)

func HomeDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return home
}

func UserApplicationsDir() string {
	home := HomeDir()
	if home == "" {
		return ""
	}
	return filepath.Join(home, ".local", "share", "applications")
}

func IsUserApplicationPath(path string) bool {
	userDir := UserApplicationsDir()
	if userDir == "" {
		return false
	}
	rel, err := filepath.Rel(userDir, path)
	if err != nil || rel == "." || rel == "" || filepath.IsAbs(rel) {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(os.PathSeparator))
}
