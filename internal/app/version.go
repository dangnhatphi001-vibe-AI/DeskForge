package app

const (
	Version = "0.3.0"
	Name    = "DeskForge"
)

func VersionString() string {
	return Name + " " + Version
}
