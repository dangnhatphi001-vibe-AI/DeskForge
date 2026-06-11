package doctor

import (
	"time"

	"github.com/dangnhatphi001/deskforge/internal/diag"
)

type ScanReport struct {
	GeneratedAt    time.Time          `json:"generated_at"`
	System         SystemInfo         `json:"system"`
	Desktop        DesktopInfo        `json:"desktop"`
	Audio          AudioInfo          `json:"audio"`
	Memory         MemoryInfo         `json:"memory"`
	Storage        []StorageInfo      `json:"storage"`
	DeveloperTools []ToolInfo         `json:"developer_tools"`
	Services       []diag.CheckResult `json:"services"`
	Warnings       []diag.CheckResult `json:"warnings,omitempty"`
}

type SystemInfo struct {
	OSName    string `json:"os_name,omitempty"`
	OSVersion string `json:"os_version,omitempty"`
	Kernel    string `json:"kernel,omitempty"`
	CPUModel  string `json:"cpu_model,omitempty"`
	ZramFound bool   `json:"zram_found"`
}

type DesktopInfo struct {
	SessionType string `json:"session_type,omitempty"`
	Desktop     string `json:"desktop,omitempty"`
}

type AudioInfo struct {
	PipeWireDetected bool `json:"pipewire_detected"`
	WirePlumberFound bool `json:"wireplumber_found"`
}

type MemoryInfo struct {
	MemTotalKB     uint64 `json:"mem_total_kb"`
	MemAvailableKB uint64 `json:"mem_available_kb"`
	SwapTotalKB    uint64 `json:"swap_total_kb"`
	SwapFreeKB     uint64 `json:"swap_free_kb"`
}

type StorageInfo struct {
	Path        string  `json:"path"`
	TotalBytes  uint64  `json:"total_bytes"`
	FreeBytes   uint64  `json:"free_bytes"`
	UsedPercent float64 `json:"used_percent"`
}

type ToolInfo struct {
	Name  string `json:"name"`
	Found bool   `json:"found"`
	Path  string `json:"path,omitempty"`
}

type SafeFixPlan struct {
	Message  string                  `json:"message"`
	Commands []diag.SuggestedCommand `json:"commands"`
}
