package audio

import "github.com/dangnhatphi001/deskforge/internal/diag"

type ToolStatus struct {
	Name      string `json:"name"`
	Found     bool   `json:"found"`
	Path      string `json:"path,omitempty"`
	Required  bool   `json:"required"`
	UsedFor   string `json:"used_for"`
	ErrorText string `json:"error,omitempty"`
}

type AudioProfile struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Available   bool   `json:"available"`
}

type AudioCard struct {
	Name          string         `json:"name"`
	Description   string         `json:"description,omitempty"`
	ActiveProfile string         `json:"active_profile,omitempty"`
	Profiles      []AudioProfile `json:"profiles,omitempty"`
	BluetoothLike bool           `json:"bluetooth_like"`
}

type AudioStatus struct {
	Tools       []ToolStatus       `json:"tools"`
	Services    []diag.CheckResult `json:"services"`
	Cards       []AudioCard        `json:"cards"`
	WPCTLStatus string             `json:"wpctl_status,omitempty"`
	Checks      []diag.CheckResult `json:"checks,omitempty"`
}

type ProfilePlan struct {
	Mode        string                  `json:"mode"`
	CardName    string                  `json:"card_name,omitempty"`
	ProfileName string                  `json:"profile_name,omitempty"`
	Message     string                  `json:"message"`
	Commands    []diag.SuggestedCommand `json:"commands,omitempty"`
	Suggestions []string                `json:"suggestions,omitempty"`
}

type RepairPlan struct {
	Message  string                  `json:"message"`
	Commands []diag.SuggestedCommand `json:"commands"`
}
