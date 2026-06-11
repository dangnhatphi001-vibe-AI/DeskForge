package diag

type Severity string

const (
	SeverityOK      Severity = "OK"
	SeverityInfo    Severity = "Info"
	SeverityWarning Severity = "Warning"
	SeverityError   Severity = "Error"
)

func (s Severity) String() string {
	if s == "" {
		return string(SeverityInfo)
	}
	return string(s)
}
