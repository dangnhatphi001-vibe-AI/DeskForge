package diag

type SuggestedCommand struct {
	Label        string   `json:"label"`
	Command      []string `json:"command"`
	RequiresRoot bool     `json:"requires_root"`
	Risk         string   `json:"risk"`
	DryRunOnly   bool     `json:"dry_run_only"`
}

type CheckResult struct {
	ID          string             `json:"id"`
	Title       string             `json:"title"`
	Severity    Severity           `json:"severity"`
	Message     string             `json:"message"`
	Details     []string           `json:"details,omitempty"`
	Suggestions []string           `json:"suggestions,omitempty"`
	Commands    []SuggestedCommand `json:"commands,omitempty"`
}
