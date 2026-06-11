package display

import (
	"os"
	"path/filepath"
	"sort"
	"sync"

	"github.com/dangnhatphi001/deskforge/internal/system"
)

type Scanner struct {
	SearchDirs []string
}

func NewScanner() Scanner {
	dirs := []string{"/usr/share/applications"}
	if userDir := system.UserApplicationsDir(); userDir != "" {
		dirs = append(dirs, userDir)
	}
	return Scanner{SearchDirs: dirs}
}

func (s Scanner) Scan() ([]ElectronApp, error) {
	// Collect all .desktop file paths first
	var paths []string
	for _, dir := range s.SearchDirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, item := range entries {
			if item.IsDir() || filepath.Ext(item.Name()) != ".desktop" {
				continue
			}
			paths = append(paths, filepath.Join(dir, item.Name()))
		}
	}

	// Parse and filter in parallel
	var mu sync.Mutex
	var wg sync.WaitGroup
	apps := make([]ElectronApp, 0, len(paths)/4)

	for _, path := range paths {
		wg.Add(1)
		go func(p string) {
			defer wg.Done()
			data, err := os.ReadFile(p)
			if err != nil {
				return
			}
			entry := ParseDesktopEntry(p, string(data))
			if !IsLikelyElectron(entry) {
				return
			}
			userWritable := system.IsUserApplicationPath(p)
			alreadyPatched := HasWaylandFlags(entry.Exec)
			manual := entry.Exec == ""
			status := "Can improve"
			if alreadyPatched {
				status = "Already patched"
			}
			if manual {
				status = "Needs manual check"
			}
			app := ElectronApp{
				Entry:           entry,
				Status:          status,
				UserWritable:    userWritable,
				NeedsUserCopy:   !userWritable,
				LikelyElectron:  true,
				AlreadyPatched:  alreadyPatched,
				NeedsManualWork: manual,
			}
			mu.Lock()
			apps = append(apps, app)
			mu.Unlock()
		}(path)
	}

	wg.Wait()

	sort.Slice(apps, func(i, j int) bool {
		if apps[i].Entry.Name == apps[j].Entry.Name {
			return apps[i].Entry.Path < apps[j].Entry.Path
		}
		return apps[i].Entry.Name < apps[j].Entry.Name
	})
	return apps, nil
}
