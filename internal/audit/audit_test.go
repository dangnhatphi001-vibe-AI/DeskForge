package audit

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestWriterLog(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "history.jsonl")

	w := NewWriter()
	w.SetPath(logPath)

	entry := Entry{
		Timestamp: time.Now(),
		Module:    "audio",
		Action:    "music-profile",
		Success:   true,
		Applied:   1,
		Duration:  "100ms",
	}

	if err := w.Log(entry); err != nil {
		t.Fatalf("log failed: %v", err)
	}

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}

	var read Entry
	if err := json.Unmarshal(data[:len(data)-1], &read); err != nil { // strip trailing newline
		t.Fatalf("unmarshal failed: %v", err)
	}
	if read.Module != "audio" {
		t.Fatalf("expected module 'audio', got %q", read.Module)
	}
	if read.Action != "music-profile" {
		t.Fatalf("expected action 'music-profile', got %q", read.Action)
	}
	if !read.Success {
		t.Fatal("expected success")
	}
}

func TestWriterLogAction(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "history.jsonl")

	w := NewWriter()
	w.SetPath(logPath)

	err := w.LogAction("display", "fix", true, 2, 0, 0, 500*time.Millisecond, "", "test app")
	if err != nil {
		t.Fatalf("log action failed: %v", err)
	}

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}

	var read Entry
	if err := json.Unmarshal(data[:len(data)-1], &read); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if read.Module != "display" {
		t.Fatalf("expected module 'display', got %q", read.Module)
	}
}

func TestWriterMultipleEntries(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "history.jsonl")

	w := NewWriter()
	w.SetPath(logPath)

	for i := 0; i < 3; i++ {
		if err := w.Log(Entry{
			Timestamp: time.Now(),
			Module:    "test",
			Action:    "action",
			Success:   true,
		}); err != nil {
			t.Fatal(err)
		}
	}

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}

	// Count newlines
	count := 0
	for _, b := range data {
		if b == '\n' {
			count++
		}
	}
	if count != 3 {
		t.Fatalf("expected 3 entries, got %d", count)
	}
}

func TestWriterLogPath(t *testing.T) {
	w := NewWriter()
	path := w.LogPath()
	if path == "" {
		t.Skip("cannot determine log path (no home dir)")
	}
	if !filepath.IsAbs(path) {
		t.Fatal("expected absolute path")
	}
}

func TestWriterSetPath(t *testing.T) {
	w := NewWriter()
	w.SetPath("/tmp/test-audit.jsonl")
	if w.LogPath() != "/tmp/test-audit.jsonl" {
		t.Fatal("expected custom path")
	}
}

func TestWriterAutoTimestamp(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "history.jsonl")

	w := NewWriter()
	w.SetPath(logPath)

	entry := Entry{
		Module:  "test",
		Action:  "auto-timestamp",
		Success: true,
	}

	before := time.Now()
	if err := w.Log(entry); err != nil {
		t.Fatal(err)
	}
	after := time.Now()

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}

	var read Entry
	if err := json.Unmarshal(data[:len(data)-1], &read); err != nil {
		t.Fatal(err)
	}

	if read.Timestamp.Before(before) || read.Timestamp.After(after) {
		t.Fatal("timestamp not set correctly")
	}
}

func TestWriterDirectoryCreation(t *testing.T) {
	dir := t.TempDir()
	logPath := filepath.Join(dir, "subdir", "deep", "history.jsonl")

	w := NewWriter()
	w.SetPath(logPath)

	if err := w.Log(Entry{Module: "test", Action: "test"}); err != nil {
		t.Fatalf("log failed: %v", err)
	}

	if _, err := os.Stat(logPath); os.IsNotExist(err) {
		t.Fatal("log file should exist")
	}
}
