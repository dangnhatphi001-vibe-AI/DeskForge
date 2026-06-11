package gui

import (
	"sync"
	"time"

	"github.com/dangnhatphi001/deskforge/internal/audio"
	"github.com/dangnhatphi001/deskforge/internal/diag"
	"github.com/dangnhatphi001/deskforge/internal/display"
	"github.com/dangnhatphi001/deskforge/internal/doctor"
)

type AppState struct {
	mu           sync.RWMutex
	AudioStatus  *audio.AudioStatus
	DoctorReport *doctor.ScanReport
	DisplayApps  []display.ElectronApp
	LastError    string
	Busy         bool
	Verbose      bool
	ApplyMode    bool
	Timeout      time.Duration
	LastScan     time.Time
}

type StateSnapshot struct {
	AudioStatus  *audio.AudioStatus
	DoctorReport *doctor.ScanReport
	DisplayApps  []display.ElectronApp
	LastError    string
	Busy         bool
	Verbose      bool
	ApplyMode    bool
	Timeout      time.Duration
	LastScan     time.Time
}

func NewState(timeout time.Duration) *AppState {
	return &AppState{Timeout: timeout}
}

func (s *AppState) Snapshot() StateSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var audioCopy *audio.AudioStatus
	if s.AudioStatus != nil {
		value := *s.AudioStatus
		value.Tools = append([]audio.ToolStatus(nil), s.AudioStatus.Tools...)
		value.Services = append([]diag.CheckResult(nil), s.AudioStatus.Services...)
		value.Cards = append([]audio.AudioCard(nil), s.AudioStatus.Cards...)
		value.Checks = append([]diag.CheckResult(nil), s.AudioStatus.Checks...)
		audioCopy = &value
	}

	var doctorCopy *doctor.ScanReport
	if s.DoctorReport != nil {
		value := *s.DoctorReport
		value.Storage = append([]doctor.StorageInfo(nil), s.DoctorReport.Storage...)
		value.DeveloperTools = append([]doctor.ToolInfo(nil), s.DoctorReport.DeveloperTools...)
		value.Services = append([]diag.CheckResult(nil), s.DoctorReport.Services...)
		value.Warnings = append([]diag.CheckResult(nil), s.DoctorReport.Warnings...)
		doctorCopy = &value
	}

	return StateSnapshot{
		AudioStatus:  audioCopy,
		DoctorReport: doctorCopy,
		DisplayApps:  append([]display.ElectronApp(nil), s.DisplayApps...),
		LastError:    s.LastError,
		Busy:         s.Busy,
		Verbose:      s.Verbose,
		ApplyMode:    s.ApplyMode,
		Timeout:      s.Timeout,
		LastScan:     s.LastScan,
	}
}

func (s *AppState) SetBusy(message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Busy = true
	s.LastError = message
}

func (s *AppState) SetError(message string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Busy = false
	s.LastError = message
}

func (s *AppState) FinishBusy() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Busy {
		s.Busy = false
		s.LastError = ""
	}
}

func (s *AppState) SetVerbose(verbose bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Verbose = verbose
}

func (s *AppState) SetApplyMode(apply bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ApplyMode = apply
}

func (s *AppState) SetAudioStatus(status audio.AudioStatus, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Busy = false
	s.AudioStatus = &status
	s.LastError = errorString(err)
	s.LastScan = time.Now()
}

func (s *AppState) SetDoctorReport(report doctor.ScanReport, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Busy = false
	s.DoctorReport = &report
	s.LastError = errorString(err)
	s.LastScan = time.Now()
}

func (s *AppState) SetDisplayApps(apps []display.ElectronApp, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Busy = false
	s.DisplayApps = append([]display.ElectronApp(nil), apps...)
	s.LastError = errorString(err)
	s.LastScan = time.Now()
}

func (s *AppState) SetFullScan(status audio.AudioStatus, doctorReport doctor.ScanReport, apps []display.ElectronApp, errText string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Busy = false
	s.AudioStatus = &status
	s.DoctorReport = &doctorReport
	s.DisplayApps = append([]display.ElectronApp(nil), apps...)
	s.LastError = errText
	s.LastScan = time.Now()
}

func errorString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func audioSummary(status *audio.AudioStatus) string {
	if status == nil {
		return "Unknown"
	}
	for _, check := range status.Services {
		if check.Severity == diag.SeverityError {
			return "Error"
		}
		if check.Severity == diag.SeverityWarning {
			return "Warning"
		}
	}
	for _, tool := range status.Tools {
		if tool.Required && !tool.Found {
			return "Warning"
		}
	}
	if len(status.Checks) > 0 {
		return "Warning"
	}
	return "OK"
}

func doctorSummary(report *doctor.ScanReport) string {
	if report == nil {
		return "Unknown"
	}
	if len(report.Warnings) > 0 {
		return "Warning"
	}
	return "OK"
}

func displaySummary(apps []display.ElectronApp) string {
	if apps == nil {
		return "Unknown"
	}
	for _, app := range apps {
		if app.NeedsManualWork {
			return "Warning"
		}
		if !app.AlreadyPatched {
			return "Warning"
		}
	}
	return "OK"
}
