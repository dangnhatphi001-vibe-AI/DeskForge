package display

type DesktopEntry struct {
	Path           string            `json:"path"`
	Name           string            `json:"name,omitempty"`
	Exec           string            `json:"exec,omitempty"`
	Icon           string            `json:"icon,omitempty"`
	Type           string            `json:"type,omitempty"`
	Categories     string            `json:"categories,omitempty"`
	StartupWMClass string            `json:"startup_wm_class,omitempty"`
	Fields         map[string]string `json:"fields,omitempty"`
}

type ElectronApp struct {
	Entry           DesktopEntry `json:"entry"`
	Status          string       `json:"status"`
	UserWritable    bool         `json:"user_writable"`
	NeedsUserCopy   bool         `json:"needs_user_copy"`
	LikelyElectron  bool         `json:"likely_electron"`
	AlreadyPatched  bool         `json:"already_patched"`
	NeedsManualWork bool         `json:"needs_manual_work"`
}

type DisplayPlan struct {
	AppName      string   `json:"app_name"`
	SourcePath   string   `json:"source_path"`
	TargetPath   string   `json:"target_path,omitempty"`
	BackupPath   string   `json:"backup_path,omitempty"`
	OriginalExec string   `json:"original_exec,omitempty"`
	PlannedExec  string   `json:"planned_exec,omitempty"`
	Operations   []string `json:"operations"`
}
