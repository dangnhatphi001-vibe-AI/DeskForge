package doctor

import (
	"fmt"
	"io"
)

func PrintScan(w io.Writer, report ScanReport) {
	fmt.Fprintln(w, "System")
	fmt.Fprintf(w, "  OS: %s\n", fallback(report.System.OSName, "unknown"))
	fmt.Fprintf(w, "  Kernel: %s\n", fallback(report.System.Kernel, "unknown"))
	fmt.Fprintf(w, "  CPU: %s\n", fallback(report.System.CPUModel, "unknown"))
	fmt.Fprintf(w, "  zram: %t\n", report.System.ZramFound)

	fmt.Fprintln(w)
	fmt.Fprintln(w, "Desktop")
	fmt.Fprintf(w, "  Session: %s\n", fallback(report.Desktop.SessionType, "unknown"))
	fmt.Fprintf(w, "  Desktop: %s\n", fallback(report.Desktop.Desktop, "unknown"))

	fmt.Fprintln(w)
	fmt.Fprintln(w, "Audio")
	fmt.Fprintf(w, "  PipeWire detected: %t\n", report.Audio.PipeWireDetected)
	fmt.Fprintf(w, "  WirePlumber detected: %t\n", report.Audio.WirePlumberFound)
	for _, service := range report.Services {
		fmt.Fprintf(w, "  %s: %s - %s\n", service.Title, service.Severity, service.Message)
	}

	fmt.Fprintln(w)
	fmt.Fprintln(w, "Memory")
	fmt.Fprintf(w, "  RAM total: %d MB\n", report.Memory.MemTotalKB/1024)
	fmt.Fprintf(w, "  RAM available: %d MB\n", report.Memory.MemAvailableKB/1024)
	fmt.Fprintf(w, "  Swap total: %d MB\n", report.Memory.SwapTotalKB/1024)

	fmt.Fprintln(w)
	fmt.Fprintln(w, "Storage")
	for _, disk := range report.Storage {
		fmt.Fprintf(w, "  %s: %.1f%% used\n", disk.Path, disk.UsedPercent)
	}

	fmt.Fprintln(w)
	fmt.Fprintln(w, "Developer tools")
	for _, tool := range report.DeveloperTools {
		state := "missing"
		if tool.Found {
			state = "found"
		}
		fmt.Fprintf(w, "  %s: %s\n", tool.Name, state)
	}

	fmt.Fprintln(w)
	fmt.Fprintln(w, "Warnings")
	if len(report.Warnings) == 0 {
		fmt.Fprintln(w, "  No major warnings detected.")
		return
	}
	for _, warning := range report.Warnings {
		fmt.Fprintf(w, "  %s: %s\n", warning.Title, warning.Message)
	}
}

func fallback(value, replacement string) string {
	if value == "" {
		return replacement
	}
	return value
}
