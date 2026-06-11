package display

import "testing"

func TestParseDesktopEntry(t *testing.T) {
	entry := ParseDesktopEntry("/usr/share/applications/code.desktop", `[Desktop Entry]
Name=Visual Studio Code
Exec=/usr/share/code/code --unity-launch %F
Icon=code
Type=Application
Categories=Utility;TextEditor;Development;IDE;
StartupWMClass=Code
`)
	if entry.Name != "Visual Studio Code" {
		t.Fatalf("unexpected name: %q", entry.Name)
	}
	if entry.Exec != "/usr/share/code/code --unity-launch %F" {
		t.Fatalf("unexpected exec: %q", entry.Exec)
	}
	if !IsLikelyElectron(entry) {
		t.Fatal("expected electron heuristic match")
	}
}

func TestPatchExecForWaylandPreservesFieldCodeAtEnd(t *testing.T) {
	got := PatchExecForWayland("/usr/share/code/code --unity-launch %F")
	want := "/usr/share/code/code --unity-launch --enable-features=UseOzonePlatform --ozone-platform=wayland %F"
	if got != want {
		t.Fatalf("unexpected patch:\nwant: %s\n got: %s", want, got)
	}
}

func TestPatchExecForWaylandIsIdempotent(t *testing.T) {
	input := "discord --enable-features=UseOzonePlatform --ozone-platform=wayland %U"
	got := PatchExecForWayland(input)
	if got != input {
		t.Fatalf("expected idempotent patch, got %q", got)
	}
}

func TestPatchExecForWaylandPreservesUnknownArgs(t *testing.T) {
	got := PatchExecForWayland("cursor --foo bar --ozone-platform=wayland %U")
	want := "cursor --foo bar --ozone-platform=wayland --enable-features=UseOzonePlatform %U"
	if got != want {
		t.Fatalf("unexpected patch:\nwant: %s\n got: %s", want, got)
	}
}
