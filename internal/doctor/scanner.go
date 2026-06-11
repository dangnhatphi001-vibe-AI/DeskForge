package doctor

import (
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/dangnhatphi001/deskforge/internal/diag"
	"github.com/dangnhatphi001/deskforge/internal/system"
)

type Scanner struct {
	Runner system.CommandRunner
}

func NewScanner(runner system.CommandRunner) Scanner {
	return Scanner{Runner: runner}
}

func (s Scanner) Scan(ctx context.Context) (ScanReport, error) {
	report := ScanReport{
		GeneratedAt: time.Now().UTC(),
		Desktop: DesktopInfo{
			SessionType: os.Getenv("XDG_SESSION_TYPE"),
			Desktop:     os.Getenv("XDG_CURRENT_DESKTOP"),
		},
	}

	// Run independent scans in parallel
	var wg sync.WaitGroup
	var mu sync.Mutex

	// System scan (reads files + runs uname)
	wg.Add(1)
	go func() {
		defer wg.Done()
		sys := s.scanSystem(ctx)
		mu.Lock()
		report.System = sys
		mu.Unlock()
	}()

	// Memory (reads /proc/meminfo)
	wg.Add(1)
	go func() {
		defer wg.Done()
		mem := readMeminfo("/proc/meminfo")
		mu.Lock()
		report.Memory = mem
		mu.Unlock()
	}()

	// Storage (syscall.Statfs)
	wg.Add(1)
	go func() {
		defer wg.Done()
		store := []StorageInfo{scanStorage("/")}
		if home := system.HomeDir(); home != "" && home != "/" {
			store = append(store, scanStorage(home))
		}
		mu.Lock()
		report.Storage = store
		mu.Unlock()
	}()

	// Developer tools (LookPath)
	wg.Add(1)
	go func() {
		defer wg.Done()
		tools := s.scanTools([]string{"git", "go", "node", "python3", "code"})
		mu.Lock()
		report.DeveloperTools = tools
		mu.Unlock()
	}()

	// Service checks (systemctl)
	wg.Add(1)
	go func() {
		defer wg.Done()
		services := []diag.CheckResult{
			system.IsUserServiceActive(ctx, s.Runner, "pipewire"),
			system.IsUserServiceActive(ctx, s.Runner, "wireplumber"),
			system.IsSystemServiceActive(ctx, s.Runner, "bluetooth"),
		}
		mu.Lock()
		report.Services = services
		mu.Unlock()
	}()

	wg.Wait()

	report.Audio = AudioInfo{
		PipeWireDetected: serviceOK(report.Services, "pipewire"),
		WirePlumberFound: system.HasCommand(s.Runner, "wireplumber") || serviceOK(report.Services, "wireplumber"),
	}
	report.Warnings = buildWarnings(report)
	return report, nil
}

func (s Scanner) scanSystem(ctx context.Context) SystemInfo {
	info := SystemInfo{}
	if data, err := os.ReadFile("/etc/os-release"); err == nil {
		values := system.ParseKeyValueLines(string(data))
		info.OSName = firstNonEmpty(values["PRETTY_NAME"], values["NAME"])
		info.OSVersion = values["VERSION_ID"]
	}
	if result, err := s.Runner.Run(ctx, "uname", "-r"); err == nil {
		info.Kernel = strings.TrimSpace(result.Stdout)
	}
	info.CPUModel = readCPUModel("/proc/cpuinfo")
	if matches, err := filepath.Glob("/sys/block/zram*"); err == nil && len(matches) > 0 {
		info.ZramFound = true
	}
	return info
}

func (s Scanner) scanTools(names []string) []ToolInfo {
	tools := make([]ToolInfo, 0, len(names))
	for _, name := range names {
		path, err := s.Runner.LookPath(name)
		tools = append(tools, ToolInfo{Name: name, Found: err == nil, Path: path})
	}
	return tools
}

func readMeminfo(path string) MemoryInfo {
	data, err := os.ReadFile(path)
	if err != nil {
		return MemoryInfo{}
	}
	return ParseMeminfo(string(data))
}

func ParseMeminfo(input string) MemoryInfo {
	var info MemoryInfo
	for _, line := range strings.Split(input, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		value, err := strconv.ParseUint(fields[1], 10, 64)
		if err != nil {
			continue
		}
		switch strings.TrimSuffix(fields[0], ":") {
		case "MemTotal":
			info.MemTotalKB = value
		case "MemAvailable":
			info.MemAvailableKB = value
		case "SwapTotal":
			info.SwapTotalKB = value
		case "SwapFree":
			info.SwapFreeKB = value
		}
	}
	return info
}

func readCPUModel(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range strings.Split(string(data), "\n") {
		key, value, ok := strings.Cut(line, ":")
		if ok && strings.TrimSpace(key) == "model name" {
			return strings.TrimSpace(value)
		}
	}
	return ""
}

func scanStorage(path string) StorageInfo {
	var stat syscall.Statfs_t
	if err := syscall.Statfs(path, &stat); err != nil {
		return StorageInfo{Path: path}
	}
	total := stat.Blocks * uint64(stat.Bsize)
	free := stat.Bavail * uint64(stat.Bsize)
	usedPercent := 0.0
	if total > 0 {
		usedPercent = float64(total-free) / float64(total) * 100
	}
	return StorageInfo{Path: path, TotalBytes: total, FreeBytes: free, UsedPercent: usedPercent}
}

func buildWarnings(report ScanReport) []diag.CheckResult {
	var warnings []diag.CheckResult
	if report.Memory.MemTotalKB > 0 && report.Memory.MemTotalKB < 4*1024*1024 {
		warnings = append(warnings, diag.CheckResult{
			ID:       "memory_low_ram",
			Title:    "Low RAM",
			Severity: diag.SeverityWarning,
			Message:  "This machine has less than 4 GB RAM.",
			Suggestions: []string{
				"Prefer lightweight desktop services and avoid many Electron apps at once.",
			},
		})
	}
	if report.Memory.SwapTotalKB == 0 {
		warnings = append(warnings, diag.CheckResult{
			ID:       "memory_no_swap",
			Title:    "Swap not detected",
			Severity: diag.SeverityInfo,
			Message:  "No swap was detected in /proc/meminfo.",
			Suggestions: []string{
				"Consider zram or a swap file on low-RAM systems.",
			},
		})
	}
	for _, disk := range report.Storage {
		if disk.TotalBytes > 0 && disk.UsedPercent >= 90 {
			warnings = append(warnings, diag.CheckResult{
				ID:       "storage_low_space",
				Title:    "Low disk space",
				Severity: diag.SeverityWarning,
				Message:  "Root filesystem is at least 90% used.",
			})
		}
	}
	return warnings
}

func serviceOK(checks []diag.CheckResult, needle string) bool {
	for _, check := range checks {
		if strings.Contains(check.ID, needle) && check.Severity == diag.SeverityOK {
			return true
		}
	}
	return false
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}
