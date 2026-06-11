package doctor

import "testing"

func TestParseMeminfo(t *testing.T) {
	info := ParseMeminfo(`
MemTotal:        8024064 kB
MemAvailable:   4012032 kB
SwapTotal:       2097148 kB
SwapFree:        1048576 kB
`)
	if info.MemTotalKB != 8024064 {
		t.Fatalf("unexpected MemTotal: %d", info.MemTotalKB)
	}
	if info.MemAvailableKB != 4012032 {
		t.Fatalf("unexpected MemAvailable: %d", info.MemAvailableKB)
	}
	if info.SwapTotalKB != 2097148 {
		t.Fatalf("unexpected SwapTotal: %d", info.SwapTotalKB)
	}
	if info.SwapFreeKB != 1048576 {
		t.Fatalf("unexpected SwapFree: %d", info.SwapFreeKB)
	}
}
