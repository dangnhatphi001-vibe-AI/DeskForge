package audit

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Entry represents a single audit log entry.
type Entry struct {
	Timestamp  time.Time `json:"timestamp"`
	Module     string    `json:"module"`
	Action     string    `json:"action"`
	Success    bool      `json:"success"`
	Applied    int       `json:"applied,omitempty"`
	Failed     int       `json:"failed,omitempty"`
	RolledBack int       `json:"rolled_back,omitempty"`
	Duration   string    `json:"duration,omitempty"`
	Error      string    `json:"error,omitempty"`
	Details    string    `json:"details,omitempty"`
}

// Writer writes audit entries to a local JSONL file.
type Writer struct {
	path string
}

// NewWriter creates a new audit writer.
func NewWriter() *Writer {
	return &Writer{}
}

// Log writes an audit entry.
func (w *Writer) Log(entry Entry) error {
	if entry.Timestamp.IsZero() {
		entry.Timestamp = time.Now()
	}

	path := w.logPath()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		return fmt.Errorf("failed to create audit log directory: %w", err)
	}

	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return fmt.Errorf("failed to open audit log: %w", err)
	}
	defer f.Close()

	data, err := json.Marshal(entry)
	if err != nil {
		return fmt.Errorf("failed to marshal audit entry: %w", err)
	}

	if _, err := f.Write(append(data, '\n')); err != nil {
		return fmt.Errorf("failed to write audit entry: %w", err)
	}

	return nil
}

// LogAction logs an action result.
func (w *Writer) LogAction(module, action string, success bool, applied, failed, rolledBack int, duration time.Duration, errStr, details string) error {
	return w.Log(Entry{
		Timestamp:  time.Now(),
		Module:     module,
		Action:     action,
		Success:    success,
		Applied:    applied,
		Failed:     failed,
		RolledBack: rolledBack,
		Duration:   duration.String(),
		Error:      errStr,
		Details:    details,
	})
}

// LogPath returns the path to the audit log file.
func (w *Writer) LogPath() string {
	return w.logPath()
}

func (w *Writer) logPath() string {
	if w.path != "" {
		return w.path
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".local", "state", "deskforge", "history.jsonl")
}

// SetPath overrides the default log path. Useful for testing.
func (w *Writer) SetPath(path string) {
	w.path = path
}
